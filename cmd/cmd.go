package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var bannerlg = lipgloss.NewStyle().
	Bold(true).
	Align(lipgloss.Center).
	//Border(lipgloss.NormalBorder(), false, false, true, false).
	Width(45)

var rowlg = lipgloss.NewStyle().
	Bold(true).
	Padding(0, 2).
	Background(lipgloss.Color("255")).
	Foreground(lipgloss.Color("0"))

func banner(title string) {
	fmt.Println(bannerlg.Render(strings.ToUpper(title)))
}

func RootCmd() *cobra.Command {
	var cmd = &cobra.Command{
		Use:   "perfstats",
		Short: "perfstats - CLI to process server performance stats",
	}

	cmd.AddCommand(CpuCmd())
	cmd.AddCommand(MemCmd())
	cmd.AddCommand(DiskCmd())
	cmd.AddCommand(ProcCmd())
	return cmd
}

func Execute() {
	if err := RootCmd().Execute(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error while running command '%s'", err)
		os.Exit(1)
	}
}

func uint64Readable(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.2f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func toPercentage(ref, total uint64) float64 {
	return float64(ref) / float64(total) * 100
}

func errorStr(err error) {
	os.Stderr.WriteString(err.Error() + "\n")
}
