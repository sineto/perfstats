package cmd

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/shirou/gopsutil/v4/process"
	"github.com/spf13/cobra"
)

var sortCmd string

func ProcCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proc",
		Short: "show top 5 processes list - use --sort=(cpu|mem) to sort processes",
		PreRunE: func(cmd *cobra.Command, args []string) error {
			switch sortCmd {
			case "cpu", "mem":
			default:
				return fmt.Errorf("invalid --sort command: %s (want cpu|mem)", sortCmd)
			}
			return nil
		},
		Run: procstats,
	}
	cmd.Flags().StringVar(&sortCmd, "sort", "cpu", "(cpu|mem)")
	return cmd
}

type ProcStats struct {
	User string  `json:"user"`
	Pid  int32   `json:"pid"`
	PCpu float64 `json:"cpu"`
	PMem float32 `json:"pmem"`
	Tty  string  `json:"tty,omitempty"`
	Cmd  string  `json:"cmd"`
}

func procstats(cmd *cobra.Command, args []string) {
	procs, err := process.Processes()
	if err != nil {
		errorStr(err)
	}

	processes := make([]ProcStats, 0, len(procs))
	for _, p := range procs {
		u, _ := p.Username()
		pid := p.Pid
		pcpu, _ := p.CPUPercent()
		pmem, _ := p.MemoryPercent()
		tty, _ := p.Terminal()
		pcmd, _ := p.Name()

		processes = append(processes, ProcStats{
			User: u,
			Pid:  pid,
			PCpu: pcpu,
			PMem: pmem,
			Tty:  tty,
			Cmd:  pcmd,
		})
	}

	switch sortCmd {
	case "cpu":
		sort.Slice(processes, func(i, j int) bool {
			return processes[i].PCpu > processes[j].PCpu
		})
	case "mem":
		sort.Slice(processes, func(i, j int) bool {
			return processes[i].PMem > processes[j].PMem
		})
	}

	banner("processes")
	ps := make([][]string, 0, 5)
	for _, p := range processes[0:5] {
		ps = append(ps, []string{
			p.User,
			strconv.Itoa(int(p.Pid)),
			fmt.Sprintf("%.2f%%", p.PCpu),
			fmt.Sprintf("%.2f%%", p.PMem),
			p.Tty,
			p.Cmd,
		})
	}

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("241"))).
		StyleFunc(func(row, col int) lipgloss.Style {
			return lipgloss.NewStyle().Padding(0, 1)
		}).
		Headers("USER", "PID", "%CPU", "%MEM", "TTY", "CMD").
		Rows(ps...)

	fmt.Println(t)
}
