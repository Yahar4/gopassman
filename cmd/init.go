package cmd

import (
	"log"

	"github.com/Yahar4/store"
	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "This function initializes storage on user machine locally",
	Run: func(cmd *cobra.Command, args []string) {
		password, err := store.ReadPassword("Enter the master-password: ")
		if err != nil {
			log.Fatal("error reading the master-password: %w", err)
		}

		confirm, err := store.ReadPassword("Confirm the master-password: ")
		if err != nil {
			log.Fatal("error confirming the master-password: %w", err)
		}

		if password != confirm {
			log.Fatal("Passwords are not matching")
		}

		if err := store.Init(password); err != nil {
			log.Fatal("Initialization failure: %w", err)
		}

		log.Print("Vault was successfully created at ~/.gopassman/vault.json")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
