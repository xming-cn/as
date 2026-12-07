package main

import (
	"fmt"
	"log"
	"os"

	"charm.land/huh/v2"
)

func ParseArguments() (config RoleConfig, method string, err error) {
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

	if err := selectParameters(&config, &method); err != nil {
		log.Fatalf("Complete parameters: %v", err)
	}
	return config, method, nil
}

func selectParameters(roleConfig *RoleConfig, method *string) error {
	roles, err := LoadRoles()
	if err != nil {
		return fmt.Errorf("Failed to load roles: %v", err)
	}

	options := make([]huh.Option[RoleConfig], 0, len(roles))
	for _, c := range roles {
		options = append(options, huh.NewOption(c.Alias, c))
	}

	groups := []*huh.Group{
		huh.NewGroup(
			huh.NewSelect[RoleConfig]().
				Title("Select an AWS Role").
				Options(options...).
				Value(roleConfig).
				DescriptionFunc(func() string {
					return fmt.Sprintf("%v %v", roleConfig.ARN, roleConfig.Duration)
				}, roleConfig),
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
