package cmd

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"
)

var profilesCmd = &cobra.Command{
	Use:   "profiles",
	Short: "Manage user profiles (Business/Enterprise plan)",
	Long: `Create and manage multiple user profiles under your primary account.

Each user profile can link one connection per social network. Use the
--profile-key global flag (or AYRSHARE_PROFILE_KEY env var) to act on
behalf of a specific user profile.

Requires a Business or Enterprise plan.`,
}

var profilesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new user profile",
	Long: `Create a new user profile under your primary profile.

Examples:
  ayrshare profiles create --title "Client ABC"
  ayrshare profiles create --title "Agency Client" --group "agencies"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		title, _ := cmd.Flags().GetString("title")
		group, _ := cmd.Flags().GetString("group")

		if title == "" {
			return fmt.Errorf("--title is required")
		}

		body := map[string]interface{}{"title": title}
		if group != "" {
			body["group"] = group
		}

		return handleResult(c.Post("/profiles/create-profile", body))
	},
}

var profilesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all user profiles",
	Long: `Get all profiles associated with the primary profile.

Examples:
  ayrshare profiles list
  ayrshare profiles list --platform instagram`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		q := url.Values{}
		if v, _ := cmd.Flags().GetString("platform"); v != "" {
			q.Set("platform", v)
		}
		return handleResult(c.Get("/profiles", q))
	},
}

var profilesDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a user profile",
	Long: `Permanently delete a user profile and all associated posts.

Examples:
  ayrshare profiles delete --title "Client ABC"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		title, _ := cmd.Flags().GetString("title")
		if title == "" {
			return fmt.Errorf("--title is required")
		}

		body := map[string]interface{}{"title": title}
		return handleResult(c.Delete("/profiles", body))
	},
}

var profilesUnlinkCmd = &cobra.Command{
	Use:   "unlink <platform>",
	Short: "Unlink a social network from a profile",
	Long: `Disconnect a social network from the current profile.

Platforms: bluesky, facebook, gmb, instagram, linkedin, pinterest, reddit, snapchat, telegram, tiktok, twitter, youtube

Examples:
  ayrshare profiles unlink twitter
  ayrshare profiles unlink instagram --profile-key <key>`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		body := map[string]interface{}{"platform": args[0]}
		return handleResult(c.Delete("/profiles/social", body))
	},
}

var profilesUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a user profile",
	Long: `Update a profile's title, visibility, or disabled social networks. The profile is identified by the --profile-key flag.

Examples:
  ayrshare profiles update --profile-key PK123 --title "New Title"
  ayrshare profiles update --profile-key PK123 --hide-title
  ayrshare profiles update --profile-key PK123 --disabled-social twitter,facebook`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		title, _ := cmd.Flags().GetString("title")
		hideTitle, _ := cmd.Flags().GetBool("hide-title")
		disabledSocial, _ := cmd.Flags().GetString("disabled-social")

		body := buildMap(
			"title", title,
			"hideTitle", hideTitle,
			"disabledSocial", parsePlatforms(disabledSocial),
		)
		return handleResult(c.Put("/profiles", body))
	},
}

var profilesGenerateJWTCmd = &cobra.Command{
	Use:   "generate-jwt",
	Short: "Generate a JWT for social account linking",
	Long: `Generate a JSON Web Token URL for single sign-on social account linking. The JWT URL is valid for 5 minutes by default. Requires the domain and private key from your Business plan onboarding. The returned URL opens a page where users can link their social accounts.

Examples:
  ayrshare profiles generate-jwt --domain myapp.com --private-key "$(cat private.key)" --profile-key-jwt PK123`,
	RunE: func(cmd *cobra.Command, args []string) error {
		c := newClient()
		domain, _ := cmd.Flags().GetString("domain")
		privateKey, _ := cmd.Flags().GetString("private-key")
		profileKeyJWT, _ := cmd.Flags().GetString("profile-key-jwt")
		logout, _ := cmd.Flags().GetBool("logout")
		redirect, _ := cmd.Flags().GetString("redirect")
		verify, _ := cmd.Flags().GetBool("verify")
		expiresIn, _ := cmd.Flags().GetInt("expires-in")

		if domain == "" {
			return fmt.Errorf("--domain is required")
		}
		if privateKey == "" {
			return fmt.Errorf("--private-key is required")
		}
		if profileKeyJWT == "" {
			return fmt.Errorf("--profile-key-jwt is required")
		}

		body := buildMap(
			"domain", domain,
			"privateKey", privateKey,
			"profileKey", profileKeyJWT,
			"logout", logout,
			"redirect", redirect,
			"verify", verify,
			"expiresIn", expiresIn,
		)
		return handleResult(c.Post("/profiles/generateJWT", body))
	},
}

func init() {
	rootCmd.AddCommand(profilesCmd)
	profilesCmd.AddCommand(profilesCreateCmd, profilesListCmd, profilesDeleteCmd, profilesUnlinkCmd, profilesUpdateCmd, profilesGenerateJWTCmd)

	cf := profilesCreateCmd.Flags()
	cf.String("title", "", "Profile title")
	cf.String("group", "", "Profile group name")

	profilesListCmd.Flags().String("platform", "", "Filter profiles by linked platform")
	profilesDeleteCmd.Flags().String("title", "", "Profile title to delete")

	profilesUpdateCmd.Flags().String("title", "", "New profile title")
	profilesUpdateCmd.Flags().Bool("hide-title", false, "Hide the profile title")
	profilesUpdateCmd.Flags().String("disabled-social", "", "Comma-separated list of social networks to disable")

	profilesGenerateJWTCmd.Flags().String("domain", "", "App domain (required)")
	profilesGenerateJWTCmd.Flags().String("private-key", "", "RSA private key string (required)")
	profilesGenerateJWTCmd.Flags().String("profile-key-jwt", "", "Profile key for JWT (required)")
	profilesGenerateJWTCmd.Flags().Bool("logout", false, "Force logout")
	profilesGenerateJWTCmd.Flags().String("redirect", "", "Redirect URL")
	profilesGenerateJWTCmd.Flags().Bool("verify", false, "Validate JWT")
	profilesGenerateJWTCmd.Flags().Int("expires-in", 0, "Token lifetime in minutes")
}
