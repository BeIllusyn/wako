package main

import (
	"errors"
	"fmt"
	"strings"
)

const upUsage = "usage: wako up <service> [<service>...]"

func cmdUp(args []string) error {
	if len(args) == 0 {
		return errors.New(upUsage)
	}
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			return fmt.Errorf("unknown flag %q (%s)", arg, upUsage)
		}
	}

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	// Validate all names before starting anything, so a typo does not leave a
	// partially started group behind.
	for _, name := range args {
		svc, ok := cfg.Services[name]
		if !ok {
			return fmt.Errorf("service %q not found (run 'wako list' to see your services)", name)
		}
		if err := checkServiceDir(name, svc); err != nil {
			return err
		}
	}

	started := make([]*RunState, 0, len(args))
	for _, name := range args {
		ready, err := startRun(name, cfg.Services[name], "", true)
		if err != nil {
			for _, st := range started {
				_, _ = stopRun(st.Name)
			}
			return err
		}
		started = append(started, ready)
	}

	for _, ready := range started {
		fmt.Printf("started %q in the background as run %q (pid %d)\n", ready.Service, ready.Name, ready.ChildPID)
	}
	if len(started) == 1 {
		fmt.Printf("stop it with: wako stop %s\n", started[0].Name)
	} else {
		fmt.Println("stop them with: wako stop --all")
	}
	return nil
}
