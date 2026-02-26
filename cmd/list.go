package cmd

import (
	"fmt"
	"log"

	"github.com/Yahar4/store"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "lists all the data you have",
	Run: func(cmd *cobra.Command, args []string) {
		password, err := store.ReadPassword("Enter master-password")
		if err != nil {
			log.Fatal("wrong master-password: %w", err)
		}

		_, entries, err := store.Load(password)
		if err != nil {
			log.Fatal(err)
		}

		if len(entries) == 0 {
			log.Fatal("vault is empty")
		}

		fmt.Println("data:")
		for _, e := range entries {
			fmt.Printf("Service: %s, password: %s\n", e.Name, e.Password)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
