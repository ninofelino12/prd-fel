package main

import (
	"fmt"
	"os"

	"github.com/ninofelino12/prd-felino/internal/agent"
	"github.com/ninofelino12/prd-felino/internal/session"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "prd-felino",
	Short: "PRD-FELINO - AI coding agent berbasis PRD",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("PRD-FELINO v1.0")
		fmt.Println("Ketik /help untuk bantuan.")
		agent.RunInteractive()
	},
}

func init() {
	rootCmd.AddCommand(session.StatusCmd())
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
