package main

import (
	"fmt"
	"strings"
)

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	Handlers map[string]func(*State, Command) error
}

func (c *Commands) run(s *State, cmd Command) error {
	handler, ok := c.Handlers[cmd.Name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
	return handler(s, cmd)
}

func (c *Commands) register(name string, f func(*State, Command) error) {
	c.Handlers[name] = f
}

func cleanInput(text string) []string {
	var fields []string
	fields = strings.Fields(text)
	for i, s := range fields {
		fields[i] = strings.ToLower(strings.TrimSpace(s))
	}
	return fields
}
