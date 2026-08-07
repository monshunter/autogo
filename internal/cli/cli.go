package cli

import (
	"fmt"
	"io"
	"strings"

	"autogo/internal/agent"
	"autogo/internal/install"
	"autogo/internal/version"
)

const usage = `Usage:
  autogo -i|--install [options] [target]

Action:
  -i, --install              Install or update the Harness

Options:
  -a, --agent NAME           Agent host: codex or claude-code (default: codex)
      --lang LANG            Harness language: zh-CN (default: zh-CN)
      --resource-root DIR    Load a Harness pack from DIR (for development/debugging)
  -t, --target DIR           Target project (default: current directory)
      --dry-run              Preview without writing
      --force                Back up and replace local changes
      --no-migrate-legacy    Skip safe v0.1 Harness migration
  -v, --version              Print the autogo version
  -h, --help                 Show this help
`

type options struct {
	install         bool
	agent           string
	lang            string
	resourceRoot    string
	target          string
	targetSet       bool
	dryRun          bool
	force           bool
	noMigrateLegacy bool
	help            bool
	version         bool
}

func Run(arguments []string, stdout, stderr io.Writer) int {
	parsed, err := parse(arguments)
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n\n%s", err, usage)
		return 2
	}
	if parsed.help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if parsed.version {
		fmt.Fprintf(stdout, "autogo %s\n", version.Current)
		return 0
	}

	lifecycleOptions := install.Options{
		Target:          parsed.target,
		Agent:           parsed.agent,
		AutogoVersion:   version.Current,
		ResourceRoot:    parsed.resourceRoot,
		Locale:          parsed.lang,
		DryRun:          parsed.dryRun,
		Force:           parsed.force,
		NoMigrateLegacy: parsed.noMigrateLegacy,
	}
	report, err := install.Install(lifecycleOptions)
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return 1
	}
	printReport(stdout, report)
	return 0
}

func parse(arguments []string) (options, error) {
	result := options{agent: agent.Default, lang: "zh-CN", target: "."}
	positionals := make([]string, 0, 1)
	for index := 0; index < len(arguments); index++ {
		argument := arguments[index]
		switch {
		case argument == "--":
			positionals = append(positionals, arguments[index+1:]...)
			index = len(arguments)
		case argument == "-i" || argument == "--install":
			if result.install {
				return options{}, fmt.Errorf("--install was provided more than once")
			}
			result.install = true
		case argument == "-a" || argument == "--agent":
			index++
			if index >= len(arguments) {
				return options{}, fmt.Errorf("%s requires a value", argument)
			}
			result.agent = arguments[index]
		case strings.HasPrefix(argument, "--agent="):
			result.agent = strings.TrimPrefix(argument, "--agent=")
		case argument == "--lang":
			index++
			if index >= len(arguments) {
				return options{}, fmt.Errorf("%s requires a value", argument)
			}
			result.lang = arguments[index]
		case strings.HasPrefix(argument, "--lang="):
			result.lang = strings.TrimPrefix(argument, "--lang=")
		case argument == "--resource-root":
			index++
			if index >= len(arguments) {
				return options{}, fmt.Errorf("%s requires a value", argument)
			}
			result.resourceRoot = arguments[index]
		case strings.HasPrefix(argument, "--resource-root="):
			result.resourceRoot = strings.TrimPrefix(argument, "--resource-root=")
		case argument == "-t" || argument == "--target":
			index++
			if index >= len(arguments) {
				return options{}, fmt.Errorf("%s requires a value", argument)
			}
			result.target = arguments[index]
			result.targetSet = true
		case strings.HasPrefix(argument, "--target="):
			result.target = strings.TrimPrefix(argument, "--target=")
			result.targetSet = true
		case argument == "--dry-run":
			result.dryRun = true
		case argument == "--force":
			result.force = true
		case argument == "--no-migrate-legacy":
			result.noMigrateLegacy = true
		case argument == "-h" || argument == "--help":
			result.help = true
		case argument == "-v" || argument == "--version":
			result.version = true
		case strings.HasPrefix(argument, "-"):
			return options{}, fmt.Errorf("unknown option: %s", argument)
		default:
			positionals = append(positionals, argument)
		}
	}
	if result.help || result.version {
		if result.help && result.version {
			return options{}, fmt.Errorf("--help and --version cannot be combined")
		}
		if result.install || len(positionals) > 0 || result.targetSet || result.dryRun || result.force || result.noMigrateLegacy || result.agent != agent.Default || result.lang != "zh-CN" || result.resourceRoot != "" {
			return options{}, fmt.Errorf("--help and --version must be used alone")
		}
		return result, nil
	}
	if !result.install {
		return options{}, fmt.Errorf("--install is required")
	}
	if len(positionals) > 1 {
		return options{}, fmt.Errorf("accepts at most one target directory")
	}
	if len(positionals) == 1 {
		if result.targetSet {
			return options{}, fmt.Errorf("target was provided both positionally and with --target")
		}
		result.target = positionals[0]
	}
	if strings.TrimSpace(result.target) == "" {
		return options{}, fmt.Errorf("target must not be empty")
	}
	if _, err := agent.Resolve(result.agent); err != nil {
		return options{}, err
	}
	if strings.TrimSpace(result.lang) == "" {
		return options{}, fmt.Errorf("--lang must not be empty")
	}
	if strings.TrimSpace(result.resourceRoot) == "" && result.resourceRoot != "" {
		return options{}, fmt.Errorf("--resource-root must not be empty")
	}
	return result, nil
}

func printReport(output io.Writer, report install.Report) {
	verb := "installed"
	if report.DryRun {
		verb = "would install"
	}
	if report.TargetMissing {
		fmt.Fprintf(output, "would create target directory: %s\n", report.Target)
	}
	status := "complete"
	if report.Partial() {
		status = "partial"
	}
	fmt.Fprintf(output, "Personal Agent Harness %s for %s: %s (harness=%s lang=%s)\n", verb, report.Agent, report.Target, report.HarnessVersion, report.Locale)
	fmt.Fprintf(output, "status=%s created=%d updated=%d unchanged=%d removed=%d local_modified=%d conflicts=%d\n",
		status, len(report.Created), len(report.Updated), len(report.Unchanged), len(report.RemovedLegacy)+len(report.RemovedObsolete), len(report.LocalModified), len(report.Conflicts))
	printItems(output, "preserved local modifications:", report.LocalModified)
	printItems(output, "removed legacy control-plane files:", report.RemovedLegacy)
	printItems(output, "preserved project-owned legacy files:", report.PreservedLegacy)
	printItems(output, "preserved blocks shared with another agent:", report.PreservedShared)
	if len(report.Conflicts) > 0 {
		fmt.Fprintln(output, "proposed upstream content was written under .autogo/conflicts/")
	}
	fmt.Fprintln(output, "No project task runtime or active project state was installed; the Agent creates PROGRESS.md when the first real work lifecycle starts.")
}

func printItems(output io.Writer, title string, items []string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintln(output, title)
	limit := len(items)
	if limit > 20 {
		limit = 20
	}
	for _, item := range items[:limit] {
		fmt.Fprintf(output, "  - %s\n", item)
	}
	if len(items) > limit {
		fmt.Fprintf(output, "  ... and %d more\n", len(items)-limit)
	}
}
