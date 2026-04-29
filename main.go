package main

import (
	"fmt"
	"gator/internal/config"
	"log"
	"os"
)

type State struct {
	Config config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("Error reading config: %v", err)
	}
	state := &State{Config: cfg}

	cmds := Commands{
		Handlers: make(map[string]func(*State, Command) error),
	}
	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		fmt.Println("Usage: gator <command> [args...]")
		os.Exit(1)
	}

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]

	cmd := Command{
		Name: cmdName,
		Args: cmdArgs,
	}

	err = cmds.run(state, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func handlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("Provide a user name")
	}
	username := cmd.Args[0]
	err := s.Config.SetUser(username)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Printf("User has been set to %s\n", username)
	return nil
}

func ptr[T any](v T) *T {
	return &v
}
