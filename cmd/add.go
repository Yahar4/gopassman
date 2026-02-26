package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/Yahar4/store"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "adds new service",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]

		password, err := store.ReadPassword("Enter master-password: ")
		if err != nil {
			log.Fatal("error reading master-password: %w", err)
		}

		s, entries, err := store.Load(password)
		if err != nil {
			log.Fatal("error loading vault: %w", err)
		}

		for _, e := range entries {
			if e.Name == name {
				log.Fatal("error already exists\n")
			}
		}

		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Username: ")
		username, _ := reader.ReadString('\n')
		username = strings.TrimSpace(username)

		fmt.Print("Password: ")
		pass, _ := reader.ReadString('\n')
		pass = strings.TrimSpace(pass)

		entry := store.Entry{
			Name:     name,
			Username: username,
			Password: pass,
		}
		entries = append(entries, entry)

		if err := s.Save(password, entries); err != nil {
			log.Fatal("Error saving: ", err)
		}

		fmt.Println("Successfully added")
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
