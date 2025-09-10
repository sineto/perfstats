package cmd

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/mem"
	"github.com/spf13/cobra"
)

func MemCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mem",
		Short: "Memory stats",
		Run:   memstats,
	}
}
func memstats(cmd *cobra.Command, args []string) {
	mem, err := mem.VirtualMemory()
	if err != nil {
		errorStr(err)
	}

	banner("memory")
	fmt.Print("Used:")
	fmt.Println(rowlg.Render(fmt.Sprintf("%s (%.2f%%)", uint64Readable(mem.Used), mem.UsedPercent)))

	fmt.Print("Free:")
	fmt.Println(rowlg.Render(fmt.Sprintf("%s (%.2f%%)", uint64Readable(mem.Free), toPercentage(mem.Free, mem.Total))))

	fmt.Print("Buff/Cache:")
	fmt.Println(rowlg.Render(fmt.Sprintf("%s", uint64Readable(mem.Cached))))

	fmt.Print("Total:")
	fmt.Println(rowlg.Render(fmt.Sprintf("%s", uint64Readable(mem.Total))))
}
