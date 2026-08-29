package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vortex-m/regexlab-cli/internal/api"
	"github.com/vortex-m/regexlab-cli/internal/auth"
	"github.com/vortex-m/regexlab-cli/internal/config"
)

var (
	username string
	password string
)

var authCommand = &cobra.Command{
	Use:   "auth",
	Short: "Authentication commands",
}

var registerCommand = &cobra.Command{
	Use:   "register",
	Short: "Register a new user",

	RunE: func(cmd *cobra.Command, args []string) error {

		cfg := config.Load()

		client := api.NewClient(cfg.BaseURL)

		request := api.RegisterRequest{
			Username: username,
			Password: password,
		}

		var response map[string]interface{}

		if err := client.Register(
			request,
			&response,
		); err != nil {
			return err
		}

		fmt.Println("Registration successful.")

		return nil
	},
}

var loginCommand = &cobra.Command{
	Use:   "login",
	Short: "Login to RegexLab",

	RunE: func(cmd *cobra.Command, args []string) error {

		cfg := config.Load()

		client := api.NewClient(cfg.BaseURL)

		request := api.LoginRequest{
			Username: username,
			Password: password,
		}

		var response api.LoginResponse

		if err := client.Login(
			request,
			&response,
		); err != nil {
			return err
		}

		if response.Token == "" {
			return fmt.Errorf(
				"login succeeded but no token was returned",
			)
		}

		if err := auth.SaveToken(
			response.Token,
		); err != nil {
			return err
		}

		fmt.Println("Login successful.")
		fmt.Println("JWT token saved.")

		return nil
	},
}

func init() {

	rootCmd.AddCommand(authCommand)

	authCommand.AddCommand(
		registerCommand,
		loginCommand,
	)

	registerCommand.Flags().StringVarP(
		&username,
		"username",
		"u",
		"",
		"Username",
	)

	registerCommand.Flags().StringVarP(
		&password,
		"password",
		"p",
		"",
		"Password",
	)

	loginCommand.Flags().StringVarP(
		&username,
		"username",
		"u",
		"",
		"Username",
	)

	loginCommand.Flags().StringVarP(
		&password,
		"password",
		"p",
		"",
		"Password",
	)

	_ = registerCommand.MarkFlagRequired("username")
	_ = registerCommand.MarkFlagRequired("password")

	_ = loginCommand.MarkFlagRequired("username")
	_ = loginCommand.MarkFlagRequired("password")
}
