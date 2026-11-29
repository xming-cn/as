package main

import (
	"fmt"
	"log"
	"os"

	"charm.land/huh/v2"
)

func ParseArguments() (string, string, error) {
	var targetRoleArn string
	var method string

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "console", "aksk", "assume":
			method = os.Args[1]
		case "help", "--help", "-h":
			fmt.Println(Help)
			os.Exit(0)
		default:
			log.Fatalf("Unknown command: %s", os.Args[1])
		}

		if len(os.Args) > 2 {
			log.Fatal("Too many arguments")
		}
	}

	if err := selectParameters(&targetRoleArn, &method); err != nil {
		log.Fatalf("Complete parameters: %v", err)
	}
	return targetRoleArn, method, nil
}

func selectParameters(targetRoleArn, method *string) error {
	roleOptions, err := LoadRoles()
	if err != nil {
		return fmt.Errorf("Failed to load roles: %v", err)
	}

	groups := []*huh.Group{
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select an AWS Role").
				Options(roleOptions...).
				Value(targetRoleArn).
				DescriptionFunc(func() string {
					return *targetRoleArn
				}, targetRoleArn),
		),
	}

	if *method == "" {
		groups = append(groups,
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Select an Method").
					Options(
						huh.NewOption("Into Console", "console"),
						huh.NewOption("Get AK/SK", "aksk"),
						huh.NewOption("Assume Role", "assume"),
					).
					Value(method),
			),
		)
	}

	form := huh.NewForm(groups...)

	if err := form.Run(); err != nil {
		return fmt.Errorf("Failed to form: %v", err)
	}

	return nil
}
