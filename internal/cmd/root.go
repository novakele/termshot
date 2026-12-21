// Copyright © 2020 The Homeport Team
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package cmd

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gonvenience/bunt"
	"github.com/gonvenience/neat"

	"github.com/homeport/termshot/internal/config"
	"github.com/homeport/termshot/internal/img"
	"github.com/homeport/termshot/internal/ptexec"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// version string will be injected by automation
var version string

// saveToClipboard function will be implemented by OS specific code
var saveToClipboard func(img.Scaffold) error

// defaultFilename is the default --filename template: the base name of the
// command (the {command} placeholder) followed by a timestamp, e.g.
// "git_2026-12-21_09-04-05.png".
const defaultFilename = "{command}_%Y-%m-%d_%H-%M-%S.png"

var rootCmd = &cobra.Command{
	Use:   fmt.Sprintf("%s [%s flags] [--] command [command flags] [command arguments] [...]", executableName(), executableName()),
	Short: "Creates a screenshot of terminal command output",
	Long: `Executes the provided command as-is with all flags and arguments in a pseudo
terminal and captures the generated output. The result is printed as it was
produced. Additionally, an image will be rendered in a lookalike terminal
window including all terminal colors and text decorations.
`,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if showVersion, err := cmd.Flags().GetBool("version"); showVersion && err == nil {
			if len(version) == 0 {
				version = "(development)"
			}

			// #nosec G104
			// nolint:all
			bunt.Printf("Lime{*%s*} version DimGray{%s}\n",
				executableName(),
				version,
			)

			return nil
		}

		// Apply user default values from the config file, unless disabled.
		// Explicit command-line flags always take precedence (see
		// config.ApplyTo), so this only fills in flags left untouched.
		if err := applyConfig(cmd); err != nil {
			return err
		}

		rawRead, _ := cmd.Flags().GetString("raw-read")
		rawWrite, _ := cmd.Flags().GetString("raw-write")

		// With no command and no explicit --raw-read, fall back to reading
		// piped standard input if it is not a terminal (e.g. `dig ... |
		// termshot`). If stdin is an interactive terminal instead, there is
		// nothing to render, so show the usage help.
		if autoReadStdin(args, rawRead, stdinIsPiped()) {
			rawRead = "-"
		} else if len(args) == 0 && rawRead == "" {
			return cmd.Usage()
		}

		// Now that a screenshot is actually going to be produced, make sure the
		// user has a starter config file to edit. Only done after the usage
		// check so that `termshot` with no args (just showing help) never
		// writes a file as a side effect.
		ensureDefaultConfigFile(cmd)

		var scaffold = img.NewImageCreator()
		var buf bytes.Buffer
		var pt = ptexec.New()

		// Initialise scaffold with a column sizing so that the
		// content can be wrapped accordingly
		//
		if columns, err := cmd.Flags().GetInt("columns"); err == nil && columns > 0 {
			if columns > math.MaxUint16 {
				return fmt.Errorf("columns must be %d or less: not %d", math.MaxUint16, columns)
			}
			scaffold.SetColumns(columns)
			pt.Cols(uint16(columns))
		}

		// Shrink the screenshot width to the actual content width when it is
		// narrower than the configured column count (avoids trailing dead space)
		//
		if val, err := cmd.Flags().GetBool("fit-width"); err == nil {
			scaffold.FitWidth(val)
		}

		// Change margin if requested
		if margin, err := cmd.Flags().GetInt("margin"); err == nil {
			if margin < 0 {
				return fmt.Errorf("margin must be zero or greater: not %d", margin)
			}
			scaffold.SetMargin(float64(margin))
		}

		// Change padding if requested
		if padding, err := cmd.Flags().GetInt("padding"); err == nil {
			if padding < 0 {
				return fmt.Errorf("padding must be zero or greater: not %d", padding)
			}
			scaffold.SetPadding(float64(padding))
		}

		// Disable window shadow if requested
		//
		if val, err := cmd.Flags().GetBool("no-shadow"); err == nil {
			scaffold.DrawShadow(!val)
		}

		// Select the color theme (dark by default, or light)
		//
		if theme, err := cmd.Flags().GetString("theme"); err == nil {
			switch theme {
			case "dark":
				// built-in default, nothing to do

			case "light":
				scaffold.Light(true)

			default:
				return fmt.Errorf("unknown theme %q: supported themes are \"dark\" and \"light\"", theme)
			}
		}

		// Disable window decorations (buttons) if requested
		//
		if val, err := cmd.Flags().GetBool("no-decoration"); err == nil {
			scaffold.DrawDecorations(!val)
		}

		// Configure that canvas is clipped at the end
		//
		if val, err := cmd.Flags().GetBool("clip-canvas"); err == nil {
			scaffold.ClipCanvas(val)
		}

		// Optional: Prepend command line arguments to output content
		//
		if includeCommand, err := cmd.Flags().GetBool("show-cmd"); err == nil && includeCommand && rawRead == "" {
			if err := scaffold.AddCommand(args...); err != nil {
				return err
			}
		}

		// Optional: Prepend a manual command/prompt line. This is useful when
		// the input is piped in (so the real command is unknown), e.g.
		// `dig ... | termshot --label "dig ..."`.
		if label, err := cmd.Flags().GetString("label"); err == nil && label != "" {
			if err := scaffold.AddCommand(label); err != nil {
				return err
			}
		}

		// Get the actual content for the screenshot
		//
		if rawRead == "" {
			// Run the provided command in a pseudo terminal and capture
			// the output to be later rendered into the screenshot
			bytes, err := pt.Command(args[0], args[1:]...).Run()
			if err != nil {
				return fmt.Errorf("failed to run command in pseudo terminal: %w", err)
			}
			buf.Write(bytes)

		} else {
			// Read the content from an existing file instead of
			// executing a command to read its output
			bytes, err := readFile(rawRead)
			if err != nil {
				return fmt.Errorf("failed to read contents: %w", err)
			}
			buf.Write(bytes)
		}

		// Allow manual override of command output content
		//
		if edit, err := cmd.Flags().GetBool("edit"); err == nil && edit && rawRead == "" {
			tmpFile, tmpErr := os.CreateTemp("", executableName())
			if tmpErr != nil {
				return tmpErr
			}

			defer func() { _ = os.Remove(tmpFile.Name()) }()
			// Only the path is used from here on (re-opened by WriteFile and
			// ReadFile below), so close the handle now instead of leaking it.
			_ = tmpFile.Close()

			if err := os.WriteFile(tmpFile.Name(), buf.Bytes(), os.FileMode(0600)); err != nil {
				return err
			}

			// $EDITOR commonly carries arguments (e.g. "code -w",
			// "emacsclient -t"), so split it into command plus args rather
			// than treating the whole string as one executable name.
			editor := strings.Fields(os.Getenv("EDITOR"))
			if len(editor) == 0 {
				editor = []string{"vi"}
			}

			if _, err := ptexec.New().Command(editor[0], append(editor[1:], tmpFile.Name())...).Run(); err != nil {
				return err
			}

			bytes, tmpErr := os.ReadFile(tmpFile.Name())
			if tmpErr != nil {
				return tmpErr
			}

			buf.Reset()
			buf.Write(bytes)
		}

		// Add the captured output to the scaffold
		//
		if err := scaffold.AddContent(&buf); err != nil {
			return err
		}

		// Optional: Save content as-is to a file
		//
		if rawWrite != "" {
			var output *os.File
			var err error
			switch rawWrite {
			case "-":
				output = os.Stdout

			default:
				output, err = os.Create(filepath.Clean(rawWrite))
				if err != nil {
					return fmt.Errorf("failed to create file: %w", err)
				}

				defer func() { _ = output.Close() }()
			}

			return scaffold.WriteRaw(output)
		}

		// Optional: Save image to clipboard
		//
		if toClipboard, err := cmd.Flags().GetBool("clipboard"); err == nil && toClipboard {
			return saveToClipboard(scaffold)
		}

		// Save image to file
		//
		filename, err := cmd.Flags().GetString("filename")
		if filename == "" || err != nil {
			fmt.Fprintf(os.Stderr, "empty filename given, defaulting to %s\n", defaultFilename)
			filename = defaultFilename
		}

		// Expand placeholders ({command}, {date}, {time}, {datetime} and
		// strftime-style %Y/%m/%d/... codes) so the screenshot can name itself.
		label, _ := cmd.Flags().GetString("label")
		filename = expandFilename(filename, args, label, time.Now())

		if extension := filepath.Ext(filename); extension != ".png" {
			return fmt.Errorf("file extension %q of filename %q is not supported, only png is supported", extension, filename)
		}

		file, err := os.Create(filepath.Clean(filename))
		if err != nil {
			return fmt.Errorf("failed to create file: %w", err)
		}

		defer func() { _ = file.Close() }()
		return scaffold.WritePNG(file)
	},
}

// Execute is the main entry point into the CLI code
func Execute() {
	rootCmd.SetFlagErrorFunc(func(c *cobra.Command, e error) error {
		return fmt.Errorf("unknown %s flag %w",
			executableName(),
			fmt.Errorf("issue with %v\n\nIn order to differentiate between program flags and command flags,\nuse '--' before the command so that all flags before the separator\nbelong to %s, while all others are used for the command.\n\n%s", e, executableName(), c.UsageString()),
		)
	})

	if err := rootCmd.Execute(); err != nil {
		var headline, content string

		type wrappedError interface {
			Error() string
			Unwrap() error
		}

		switch err := err.(type) {
		case wrappedError:
			headline = strings.SplitN(err.Error(), ":", 2)[0]
			content = err.Unwrap().Error()

		default:
			headline = "Error occurred"
			content = err.Error()
		}

		fmt.Fprint(os.Stderr, neat.ContentBox(
			headline,
			content,
			neat.HeadlineColor(bunt.OrangeRed),
			neat.ContentColor(bunt.LightCoral),
			neat.NoLineWrap(),
		))

		os.Exit(1)
	}
}

func executableName() string {
	if executable, err := os.Executable(); err == nil {
		return filepath.Clean(filepath.Base(executable))
	}

	return "termshot"
}

// stdinIsPiped reports whether standard input is connected to a pipe or
// redirect rather than an interactive terminal.
func stdinIsPiped() bool {
	return !term.IsTerminal(int(os.Stdin.Fd()))
}

// autoReadStdin decides whether piped standard input should be rendered as
// raw content. That only happens when no command was given, --raw-read was
// not used, and stdin is not an interactive terminal.
func autoReadStdin(args []string, rawRead string, stdinPiped bool) bool {
	return len(args) == 0 && rawRead == "" && stdinPiped
}

func readFile(name string) ([]byte, error) {
	switch name {
	case "-":
		return io.ReadAll(os.Stdin)

	default:
		return os.ReadFile(filepath.Clean(name))
	}
}

// applyConfig loads the user config file and applies its values to any flags
// that were not set explicitly on the command line. It is a no-op when
// --no-config is given. A missing default config file is not an error; a
// missing file named explicitly with --config is.
func applyConfig(cmd *cobra.Command) error {
	if noConfig, _ := cmd.Flags().GetBool("no-config"); noConfig {
		return nil
	}

	path, _ := cmd.Flags().GetString("config")
	explicit := path != ""
	if path == "" {
		var err error
		if path, err = config.DefaultPath(); err != nil || path == "" {
			// No per-user config location could be determined; nothing to do.
			return nil //nolint:nilerr
		}
	}

	cfg, warnings, err := config.Load(path)
	if err != nil {
		if !explicit && os.IsNotExist(err) {
			// Default config file simply does not exist: ignore it. Creating a
			// starter file is handled separately (ensureDefaultConfigFile), and
			// only once we know a screenshot is actually being produced.
			return nil
		}
		return fmt.Errorf("failed to read config: %w", err)
	}

	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "config %s: unknown key %q (ignored)\n", path, w)
	}

	return cfg.ApplyTo(cmd.Flags())
}

// ensureDefaultConfigFile writes a commented starter config file at the
// standard per-user location when none exists yet, so the user has something
// to edit. It is deliberately limited to that default location: an explicit
// --config path or a TERMSHOT_CONFIG override is the user's to create, and a
// missing one there stays an error (via applyConfig), not a silent create.
// Failure to write is non-fatal.
func ensureDefaultConfigFile(cmd *cobra.Command) {
	if noConfig, _ := cmd.Flags().GetBool("no-config"); noConfig {
		return
	}
	if p, _ := cmd.Flags().GetString("config"); p != "" {
		return
	}
	if os.Getenv(config.EnvVar) != "" {
		return
	}

	path, err := config.DefaultPath()
	if err != nil || path == "" {
		return
	}

	if created, cerr := config.Create(path); cerr != nil {
		fmt.Fprintf(os.Stderr, "could not create default config %s: %v\n", path, cerr)
	} else if created {
		fmt.Fprintf(os.Stderr, "created default config file at %s\n", path)
	}
}

func init() {
	rootCmd.Flags().SortFlags = false

	// flags to control content
	rootCmd.Flags().BoolP("edit", "e", false, "edit content before creating screenshot")

	// flags to control look
	rootCmd.Flags().BoolP("show-cmd", "c", false, "include command in screenshot")
	rootCmd.Flags().IntP("columns", "C", 0, "force fixed number of columns in screenshot")
	rootCmd.Flags().BoolP("fit-width", "F", false, "shrink screenshot width to the content when it is narrower than --columns")
	rootCmd.Flags().IntP("margin", "m", 48, "set margin around the window")
	rootCmd.Flags().IntP("padding", "p", 24, "set padding around the content inside window")
	rootCmd.Flags().Bool("no-decoration", false, "do not draw window decorations")
	rootCmd.Flags().Bool("no-shadow", false, "do not draw window shadow")
	rootCmd.Flags().String("theme", "dark", "color theme of the window: dark or light")
	rootCmd.Flags().BoolP("clip-canvas", "s", false, "clip canvas to visible image area (no margin)")

	// flags to control content
	rootCmd.Flags().StringP("label", "l", "", "prepend a command/prompt line, useful with piped input")

	// flags for output related settings
	rootCmd.Flags().StringP("filename", "f", defaultFilename, "filename of the screenshot (supports placeholders, see --help)")

	// flags for raw output processing
	rootCmd.Flags().String("raw-write", "", "write raw output to file instead of creating a screenshot")
	rootCmd.Flags().String("raw-read", "", "read raw input from file instead of executing a command")

	// flags for the user default config file
	rootCmd.Flags().String("config", "", "path to config file (default: <user-config-dir>/termshot/config.yaml)")
	rootCmd.Flags().Bool("no-config", false, "ignore any config file and use built-in defaults")

	// internals
	rootCmd.Flags().BoolP("version", "v", false, "show version")
}
