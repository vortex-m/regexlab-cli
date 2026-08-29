package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/vortex-m/regexlab-cli/internal/api"
	"github.com/vortex-m/regexlab-cli/internal/config"
)

var (
	pattern string
	text    string
	flags   []string
)

var regexCommand = &cobra.Command{
	Use:   "regex",
	Short: "Regex operations",
}

var replacement string

var regexTestCommand = &cobra.Command{
	Use:   "test",
	Short: "Test a regular expression",

	RunE: func(cmd *cobra.Command, args []string) error {

		cfg := config.Load()

		client := api.NewClient(cfg.BaseURL)

		request := api.RegexTestRequest{
			Pattern: pattern,
			Text:    text,
			Flags:   flags,
		}

		var response api.RegexTestResponse

		err := client.TestRegex(
			request,
			&response,
		)

		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Regex Test Result")
		fmt.Println("-----------------")

		fmt.Printf(
			"Success: %v\n",
			response.Success,
		)

		fmt.Printf(
			"Matches: %d\n",
			response.MatchCount,
		)

		fmt.Printf(
			"Execution time: %d ms\n",
			response.ExecutionTimeMs,
		)

		if response.MatchCount == 0 {
			fmt.Println()
			fmt.Println("No matches found.")
			return nil
		}

		fmt.Println()
		fmt.Println("Matches:")
		fmt.Println("-----------------")

		for i, match := range response.Matches {

			fmt.Printf(
				"%d. %q [%d:%d]\n",
				i+1,
				match.Value,
				match.Start,
				match.End,
			)

			if len(match.Groups) > 0 {

				fmt.Printf(
					"   Groups: %v\n",
					match.Groups,
				)
			}

			if len(match.NamedGroups) > 0 {

				fmt.Printf(
					"   Named groups: %v\n",
					match.NamedGroups,
				)
			}
		}

		return nil
	},
}

var regexReplaceCommand = &cobra.Command{
	Use:   "replace",
	Short: "Replace regex matches",

	RunE: func(cmd *cobra.Command, args []string) error {

		cfg := config.Load()

		client := api.NewClient(cfg.BaseURL)

		request := api.RegexReplaceRequest{
			Pattern:     pattern,
			Text:        text,
			Replacement: replacement,
			Flags:       flags,
		}

		var response api.RegexReplaceResponse

		err := client.ReplaceRegex(
			request,
			&response,
		)

		if err != nil {
			return err
		}

		fmt.Println()
		fmt.Println("Regex Replace Result")
		fmt.Println("--------------------")

		fmt.Printf(
			"Success: %v\n",
			response.Success,
		)

		fmt.Printf(
			"Result: %s\n",
			response.Result,
		)

		fmt.Printf(
			"Replacements: %d\n",
			response.ReplacementCount,
		)

		fmt.Printf(
			"Execution time: %d ms\n",
			response.ExecutionTimeMs,
		)

		return nil
	},
}

func init() {

	rootCmd.AddCommand(regexCommand)

	regexCommand.AddCommand(
		regexTestCommand,
	)

	regexCommand.AddCommand(
		regexTestCommand,
		regexReplaceCommand,
	)

	regexTestCommand.Flags().StringVarP(
		&pattern,
		"pattern",
		"p",
		"",
		"Regular expression pattern",
	)

	regexTestCommand.Flags().StringVarP(
		&text,
		"text",
		"t",
		"",
		"Text to test",
	)

	regexTestCommand.Flags().StringSliceVarP(
		&flags,
		"flags",
		"f",
		[]string{},
		"Regex flags",
	)

	regexReplaceCommand.Flags().StringVarP(
		&pattern,
		"pattern",
		"p",
		"",
		"Regular expression pattern",
	)

	regexReplaceCommand.Flags().StringVarP(
		&text,
		"text",
		"t",
		"",
		"Text to process",
	)

	regexReplaceCommand.Flags().StringVarP(
		&replacement,
		"replacement",
		"r",
		"",
		"Replacement text",
	)

	regexReplaceCommand.Flags().StringSliceVarP(
		&flags,
		"flags",
		"f",
		[]string{},
		"Regex flags",
	)

	_ = regexReplaceCommand.MarkFlagRequired("pattern")
	_ = regexReplaceCommand.MarkFlagRequired("text")
	_ = regexReplaceCommand.MarkFlagRequired("replacement")
}
