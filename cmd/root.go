// Package cmd is mdbrand's command line. The help text is the documentation:
// anything a person or an agent needs in order to drive this tool should be
// reachable with --help, without opening a file.
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/carlosprados/mdbrand/internal/brand"
	"github.com/carlosprados/mdbrand/internal/exit"
	"github.com/carlosprados/mdbrand/internal/paths"
	"github.com/carlosprados/mdbrand/internal/suggest"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Version is set at build time: -ldflags "-X github.com/carlosprados/mdbrand/cmd.Version=v0.2.0"
var Version = "dev"

// version is the running mdbrand: the stamped Version, or for a binary from
// `go install …@v0.18.0`, which stamps nothing, the module version Go
// recorded. A bundle's requires: is checked against it.
func version() string {
	if Version != "dev" {
		return Version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return Version
}

var cfgFile string

// Root is the mdbrand command tree.
func Root() *cobra.Command {
	root := &cobra.Command{
		Use:   "mdbrand",
		Short: "Markdown to a branded A4 PDF, in one command",
		Long: `mdbrand turns a Markdown document into a branded A4 PDF with pandoc and
XeLaTeX, or Typst per document: cover with your logo, running header with your
logo, D2 diagrams and Vega-Lite charts rendered and sized so their text is
legible on paper. With style slides, the same document is a 16:9 deck for a
talk; with style thesis, a UPM doctoral thesis. --to docx, pptx and epub write
it for Word or Google Docs, PowerPoint and an e-reader.

The brand lives in a bundle outside this tool — a directory with a brand.yaml,
a logo and colours — so the same document can be published under a different
identity by changing one word.

  mdbrand example                      worked examples to start from: report, note, letter,
                                       data, essay, talk with speaker notes, thesis
  mdbrand example carta                write one out, then build it
  mdbrand build report.md              build using the document's own front matter
  mdbrand new report.md                a bare scaffold, when no example is near
  mdbrand doctor                       check the toolchain and say how to fix it
  mdbrand brand list                   what bundles are installed
  mdbrand brand validate amplia        diagnose a bundle before it bites
  mdbrand skill install                install the agent skill, for AI assistants

Exit status says who has to act: 0 built; 1 the document or its bundle would
make a defective PDF, and the message names the fix; 2 the command line is
wrong; 3 the machine lacks a tool, font or bundle — mdbrand doctor.

Front matter drives everything, so a build needs no flags:

  ---
  title: "Iniciativas de Inteligencia Artificial"
  subtitle: "Qué tendremos y en qué se basa"
  author: "Departamento de Tecnología — Amplía Soluciones S.L."
  date: "7 de septiembre de 2026"
  lang: es-ES
  toc: true
  mdbrand:
    brand: amplia
    style: report      # report | note | letter | slides | thesis
  ---`,
		SilenceUsage:               true,
		SilenceErrors:              true,
		Args:                       cobra.ArbitraryArgs,
		SuggestionsMinimumDistance: 2, // what cobra sets for its own message
		RunE:                       groupRun,
		// cobra.OnInitialize cannot fail, so a config problem waits here.
		// version prints whatever the configuration says.
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// config init writes the file --config names, so that file not
			// existing yet is the point, not an error.
			if cmd.Name() == "version" || cmd.Name() == "init" && cmd.Parent() != nil && cmd.Parent().Name() == "config" {
				return nil
			}
			return configErr
		},
	}

	root.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default $XDG_CONFIG_HOME/mdbrand/config.yaml)")
	root.PersistentFlags().String("brands-dir", "", "directory holding brand bundles (env MDBRAND_BRANDS_DIR)")
	_ = viper.BindPFlag("brands_dir", root.PersistentFlags().Lookup("brands-dir"))

	// A wrong flag is the typist's to fix, not the document's.
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return exit.AsUsage(err) })
	cobra.OnInitialize(initConfig)

	root.AddCommand(buildCmd(), newCmd(), exampleCmd(), doctorCmd(), brandCmd(), diagramsCmd(), auditCmd(), dataCmd(), skillCmd(), configCmd(), versionCmd())
	return root
}

func initConfig() {
	brand.ToolVersion = version()
	viper.SetEnvPrefix("MDBRAND")
	viper.AutomaticEnv()
	viper.SetDefault("brands_dir", defaultBrandsDir())
	viper.SetDefault("brand", "")
	viper.SetDefault("style", "report")
	viper.SetDefault("engine", "latex")
	viper.SetDefault("wordcount", "ib")

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		// Without a home there is no user configuration to read, and looking
		// in a relative .config/ would read whatever the current directory has.
		if dir, err := configDir(); err == nil {
			viper.AddConfigPath(dir)
		}
	}
	configErr = readConfig()
}

// configErr is what reading the configuration found wrong, for the command
// that runs to report.
var configErr error

// configKeys are the settings a config file may hold.
var configKeys = []string{"brands_dir", "brand", "style", "engine", "wordcount", "formats", "forbid", "forbid_brand"}

// readConfig reads the config file. Absent from its default place is the
// normal case. Anything else stops: a file that does not parse, a --config
// that leads nowhere, or a key misspelt is read as no configuration at all,
// and every document without a brand: of its own builds unbranded, exit 0.
func readConfig() error {
	err := viper.ReadInConfig()
	var notFound viper.ConfigFileNotFoundError
	switch {
	case errors.As(err, &notFound):
		return nil
	case err != nil && cfgFile != "" && errors.Is(err, os.ErrNotExist):
		return exit.AsUsage(fmt.Errorf("--config %s: there is no such file", cfgFile))
	case err != nil:
		return exit.AsUsage(fmt.Errorf("the config file %s cannot be read: %w\n"+
			"  Fix it — every document without a brand: of its own would build without one", viper.ConfigFileUsed(), err))
	}
	raw, err := os.ReadFile(viper.ConfigFileUsed())
	if err != nil {
		return exit.AsUsage(err)
	}
	var top map[string]any
	_ = yaml.Unmarshal(raw, &top) // viper has just parsed it
	for k := range top {
		if !slices.Contains(configKeys, k) {
			msg := fmt.Sprintf("the config file %s has a key mdbrand does not know: %s", viper.ConfigFileUsed(), k)
			if near := suggest.Closest(k, configKeys); near != "" {
				msg += " — did you mean " + near + "?"
			}
			return exit.AsUsage(fmt.Errorf("%s\n  The keys are %s", msg, strings.Join(configKeys, ", ")))
		}
	}
	return nil
}

// configDir is where mdbrand keeps its settings. With neither XDG_CONFIG_HOME
// nor a home directory there is no such place, and it says so: the home it
// ignored the error for was "", so the path came out relative, config init
// wrote into the current directory and a stray .config/ there was read as ours.
func configDir() (string, error) {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "mdbrand"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("no home directory and XDG_CONFIG_HOME is unset, so mdbrand has nowhere to keep its configuration: set HOME or XDG_CONFIG_HOME")
	}
	return filepath.Join(home, ".config", "mdbrand"), nil
}

// defaultBrandsDir is empty when there is no configuration directory, which
// brand.Load refuses by name rather than resolving against the working
// directory.
func defaultBrandsDir() string {
	dir, err := configDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "brands")
}

func brandsDir() string { return paths.Expand(viper.GetString("brands_dir")) }

// needBrandsDir is brandsDir for the commands that write or list bundles.
func needBrandsDir() (string, error) {
	if dir := brandsDir(); dir != "" {
		return dir, nil
	}
	return "", brand.ErrNoBrandsDir
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Run: func(*cobra.Command, []string) {
			fmt.Println("mdbrand " + version())
		},
	}
}

func configCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "config",
		Short: "Show where mdbrand reads its settings from",
		Args:  usageArgs(cobra.NoArgs),
		Long: `Settings resolve in this order, later wins:
  built-in default  ->  config file  ->  MDBRAND_* environment  ->  flag

The keys are brands_dir, brand, style, engine, wordcount, formats, forbid and
forbid_brand; mdbrand config init writes a file with each, explained. No config file is
the normal case; one that does not parse, a --config that leads nowhere, or an
unknown key stops every command with exit 2.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "config file : %s\n", orNone(viper.ConfigFileUsed()))
			if dir := brandsDir(); dir != "" {
				fmt.Fprintf(out, "brands_dir  : %s\n", dir)
			} else {
				fmt.Fprintf(out, "brands_dir  : (not set) %v\n", brand.ErrNoBrandsDir)
			}
			fmt.Fprintf(out, "brand       : %s\n", orNone(viper.GetString("brand")))
			fmt.Fprintf(out, "style       : %s\n", viper.GetString("style"))
			fmt.Fprintf(out, "engine      : %s\n", viper.GetString("engine"))
			fmt.Fprintf(out, "wordcount   : %s\n", viper.GetString("wordcount"))
			formats := strings.Join(viper.GetStringSlice("formats"), ",")
			if formats == "" {
				formats = "pdf (default)"
			}
			fmt.Fprintf(out, "formats     : %s\n", formats)
			return nil
		},
	}
	c.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Write a starter config file",
		RunE: func(cmd *cobra.Command, _ []string) error {
			// --config names the file to write, as it names the one to read;
			// init wrote the default one whatever it said.
			p := cfgFile
			if p == "" {
				dir, err := configDir()
				if err != nil {
					return err
				}
				p = filepath.Join(dir, "config.yaml")
			}
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			if _, err := os.Stat(p); err == nil {
				return exit.AsUsage(fmt.Errorf("%s already exists: edit it, or write a new one elsewhere with --config", p))
			}
			body := fmt.Sprintf(`# mdbrand settings.
# brands_dir is where brand bundles live. Keep it outside any code repository:
# logos and licensed fonts should not be committed.
brands_dir: %s

# Used when a document's front matter does not name one.
brand: ""
style: report

# Who typesets the PDF when a document does not say: latex (XeLaTeX) or typst.
engine: latex

# The criterion {{words}} counts by when a document does not set one: ib or all.
wordcount: ib

# What a build writes when neither --to nor the front matter says: pdf, docx,
# notes (a deck's speaker notes), or several.
formats: [pdf]

# What no document may name (a word, whole and ignoring case, or
# {pattern: <Go regexp>}), and what the documents of one bundle may not.
# forbid: [Globex]
# forbid_brand:
#   acme: [Initech]
`, defaultBrandsDir())
			if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "wrote %s\n", p)
			return nil
		},
	})
	return c
}

func orNone(s string) string {
	if s == "" {
		return "(none)"
	}
	return s
}

// groupRun is the Run of a command that only groups others. cobra reports an
// unknown command from inside Find as an untyped error, and below the root
// not at all: `mdbrand brand frob` printed the help and exited 0. A group
// that runs takes the stray argument itself and calls it a usage error, in
// cobra's own words.
func groupRun(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}
	msg := fmt.Sprintf("unknown command %q for %q", args[0], cmd.CommandPath())
	if s := cmd.SuggestionsFor(args[0]); len(s) > 0 {
		msg += "\n\nDid you mean this?\n\t" + strings.Join(s, "\n\t") + "\n"
	}
	return exit.AsUsage(errors.New(msg))
}

// usageArgs marks what an argument validator refuses as a usage error.
func usageArgs(v cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error { return exit.AsUsage(v(cmd, args)) }
}
