package cli

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "yaps",
	Short: "YouTube API Playlist Sorter",
	Long: `YAPS (YouTube API Playlist Sorter) is a CLI tool to sort your YouTube playlists
by various criteria such as views, date, duration, and more.`,
	Version: "0.1.0",
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		// Cobra already prints the error and usage, just exit
		os.Exit(1)
	}
}

// GetRootCommand returns the root command for adding subcommands
func GetRootCommand() *cobra.Command {
	return rootCmd
}
