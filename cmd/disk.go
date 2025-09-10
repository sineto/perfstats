package cmd

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/disk"
	"github.com/spf13/cobra"
)

func DiskCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "disk",
		Short: "Disk stats",
		Run:   diskstats,
	}
}

func diskstats(cmd *cobra.Command, args []string) {
	diskRoot, err := disk.Usage("/")
	if err != nil {
		errorStr(err)
	}

	diskHome, err := disk.Usage("/home")
	if err != nil {
		errorStr(err)
	}

	banner("disk")
	fmt.Print("Usage:")
	fmt.Println(rowlg.Render(fmt.Sprintf("%s (%.2f%%)",
		uint64Readable(diskRoot.Used+diskHome.Used),
		diskRoot.UsedPercent+diskHome.UsedPercent,
	)))

	fmt.Print("Free:")
	fmt.Println(rowlg.Render(fmt.Sprintf("%s (%.2f%%)",
		uint64Readable(diskRoot.Free+diskHome.Free),
		toPercentage(diskRoot.Free+diskHome.Free, diskRoot.Total+diskHome.Total),
	)))

	fmt.Print("Total:")
	fmt.Println(rowlg.Render(fmt.Sprintf("%s", uint64Readable(diskRoot.Total+diskHome.Total))))
}
