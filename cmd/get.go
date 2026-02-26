package cmd

import (
	"fmt"
	"log"

	"github.com/Yahar4/store"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get [name]",
	Short: "gets specific service data",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		password, err := store.ReadPassword("Enter master-password")
		if err != nil {
			log.Fatal("wrong master-password: %w", err)
		}

		_, entries, err := store.Load(password)
		if err != nil {
			log.Fatal("error loading vault: %w", err)
		}

		for _, e := range entries {
			if e.Name == name {
				fmt.Printf("Name: %s\n", e.Name)
				fmt.Printf("Username: %s\n", e.Username)
				fmt.Printf("Password: %s\n", e.Password)
				return
			}
		}
		log.Fatalf("Entry (%s) not found", name)
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
