package cmd

import (
	"strconv"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/spf13/cobra"

	"fmt"
)

func CpuCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "cpu",
		Short: "CPU stats",
		Run:   cpustats,
	}
}

func cpustats(cmd *cobra.Command, args []string) {
	cpuUsage, err := cpu.Percent(500*time.Millisecond, false)
	if err != nil {
		errorStr(err)
	}

	cpuCores, err := cpu.Counts(false)
	if err != nil {
		errorStr(err)
	}

	banner("cpu")
	fmt.Print("Usage:")
	fmt.Println(rowlg.Render(fmt.Sprintf("%.2f%%", cpuUsage[0])))

	fmt.Print("CPU Cores:")
	fmt.Println(rowlg.Render(strconv.Itoa(cpuCores)))
}
