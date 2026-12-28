package commands

import (
	json "encoding/json/v2"
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
)

const introPageProfessions = "therapist, doctor, nutritionist, fitness_trainer, yoga_instructor, " +
	"wellness_practitioner, reiki_healer, salon_professional, spa_professional, life_coach, career_coach, " +
	"business_coach, speech_coach, startup_mentor, academic_tutor, music_teacher, marketing_consultant, designer, " +
	"content_creator, photographer, event_planner, tech_consultant, accountant, financial_advisor, " +
	"insurance_advisor, legal_consultant, immigration_consultant, real_estate_agent, pet_care_professional, " +
	"astrologer, others"

var introPagesCmd = &cobra.Command{
	Use:   "intro-pages",
	Short: "Manage intro pages",
	Long: "Manage intro pages, the landing pages that list a workspace's scheduling links and packages. " +
		"Changes to a page's sections go to its draft; run 'intro-pages publish' to make them live.",
}

var introPagesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List intro pages",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get("/intro-pages", introPagesListParams(cmd))
		if err != nil {
			return err
		}

		printList(data, "intro_pages", nil)
		return nil
	},
}

func introPagesListParams(cmd *cobra.Command) url.Values {
	params := paginationParams(cmd)

	if search, _ := cmd.Flags().GetString("search"); search != "" {
		params.Set("search", search)
	}

	return params
}

var introPagesShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Show an intro page with its sections",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get(introPagePath(args[0]), nil)
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

var introPagesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create an intro page",
	Long: "Create an intro page from a built-in profession. Its sections are filled in for that profession " +
		"and published. Pass at least one scheduling link or package.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return sendIntroPage(cmd, "POST", "/intro-pages")
	},
}

var introPagesUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an intro page",
	Long: "Update an intro page. --scheduling-links and --packages replace the page's current lists; " +
		"leave them out to keep the lists as they are.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return sendIntroPage(cmd, "PATCH", introPagePath(args[0]))
	},
}

func sendIntroPage(cmd *cobra.Command, method, path string) error {
	c, err := getClient(cmd)
	if err != nil {
		return err
	}

	body, err := introPageBody(cmd)
	if err != nil {
		return err
	}

	request := c.Patch
	if method == "POST" {
		request = c.Post
	}

	data, err := request(path, body)
	if err != nil {
		return err
	}

	printActionResult(data, nil)
	return nil
}

func introPageBody(cmd *cobra.Command) (map[string]any, error) {
	fields, err := jsonFileOrEmpty(cmd)
	if err != nil {
		return nil, err
	}

	setChangedStrings(cmd, fields, map[string]string{
		"title":       "title",
		"slug":        "slug",
		"description": "description",
		"profession":  "profession",
	})
	setChangedBools(cmd, fields, map[string]string{"set-as-root": "set_as_root", "disabled": "disabled"})

	for flag, idKey := range map[string]string{"scheduling-links": "sid", "packages": "id"} {
		if !cmd.Flags().Changed(flag) {
			continue
		}

		raw, _ := cmd.Flags().GetString(flag)
		selection, err := introPageSelection(flag, idKey, raw)
		if err != nil {
			return nil, err
		}
		fields[strings.ReplaceAll(flag, "-", "_")] = selection
	}

	return map[string]any{"intro_page": fields}, nil
}

// A selection flag takes comma-separated IDs, or a JSON array of objects that also carry a badge or card description.
func introPageSelection(flag, idKey, raw string) ([]map[string]any, error) {
	if strings.HasPrefix(strings.TrimSpace(raw), "[") {
		var selection []map[string]any
		if err := json.Unmarshal([]byte(raw), &selection); err != nil {
			return nil, fmt.Errorf("--%s must be comma-separated IDs or a JSON array of objects: %w", flag, err)
		}
		return selection, nil
	}

	selection := []map[string]any{}
	for _, id := range splitCSV(raw) {
		selection = append(selection, map[string]any{idKey: id})
	}
	return selection, nil
}

var introPagesDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete an intro page",
	Long:  "Delete an intro page. The workspace's homepage cannot be deleted; set another page as the homepage first.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		if err := c.Delete(introPagePath(args[0])); err != nil {
			return err
		}

		printMessage("Intro page deleted.")
		return nil
	},
}

var introPagesCloneCmd = &cobra.Command{
	Use:   "clone <id>",
	Short: "Clone an intro page",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return postIntroPageAction(cmd, introPagePath(args[0])+"/clone")
	},
}

var introPagesPublishCmd = &cobra.Command{
	Use:   "publish <id>",
	Short: "Publish an intro page's draft",
	Long:  "Publish an intro page's draft. Visitors see the changes right away.",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return postIntroPageAction(cmd, introPagePath(args[0])+"/publish")
	},
}

func postIntroPageAction(cmd *cobra.Command, path string) error {
	c, err := getClient(cmd)
	if err != nil {
		return err
	}

	data, err := c.Post(path, nil)
	if err != nil {
		return err
	}

	printActionResult(data, nil)
	return nil
}

var introPagesSettingsCmd = &cobra.Command{
	Use:   "settings",
	Short: "Manage an intro page's SEO and access control",
}

var introPagesSettingsShowCmd = &cobra.Command{
	Use:   "show <intro-page-id>",
	Short: "Show an intro page's SEO and access control settings",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get(introPagePath(args[0])+"/settings", nil)
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

var introPagesSeoUpdateCmd = &cobra.Command{
	Use:   "update-seo <intro-page-id>",
	Short: "Update an intro page's SEO settings",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := introPageSeoBody(cmd)
		if err != nil {
			return err
		}

		return patchIntroPage(cmd, introPagePath(args[0])+"/seo-setting", body)
	},
}

func introPageSeoBody(cmd *cobra.Command) (map[string]any, error) {
	fields, err := jsonFileOrEmpty(cmd)
	if err != nil {
		return nil, err
	}

	setChangedStrings(cmd, fields, map[string]string{
		"title":        "title",
		"title-suffix": "title_suffix",
		"description":  "description",
	})
	setChangedBools(cmd, fields, map[string]string{"allow-search-engine-crawl": "allow_search_engine_crawl"})
	if cmd.Flags().Changed("keywords") {
		keywords, _ := cmd.Flags().GetString("keywords")
		fields["keywords"] = splitCSV(keywords)
	}

	return map[string]any{"seo": fields}, nil
}

var introPagesAccessControlUpdateCmd = &cobra.Command{
	Use:   "update-access-control <intro-page-id>",
	Short: "Update who can view an intro page",
	Long: "Update who can view an intro page. With --auth invited, --invite-emails adds people to the invited " +
		"list and emails each of them an invitation, unless --send-invitation-email=false.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := introPageAccessControlBody(cmd)
		if err != nil {
			return err
		}

		return patchIntroPage(cmd, introPagePath(args[0])+"/access-control", body)
	},
}

func introPageAccessControlBody(cmd *cobra.Command) (map[string]any, error) {
	fields, err := jsonFileOrEmpty(cmd)
	if err != nil {
		return nil, err
	}

	setChangedStrings(cmd, fields, map[string]string{
		"auth":     "auth",
		"password": "password",
	})
	setChangedBools(cmd, fields, map[string]string{"send-invitation-email": "send_invitation_email"})
	for flag, key := range map[string]string{"allowed-keywords": "allowed_keywords", "invite-emails": "invite_emails"} {
		if cmd.Flags().Changed(flag) {
			value, _ := cmd.Flags().GetString(flag)
			fields[key] = splitCSV(value)
		}
	}

	return map[string]any{"access_control": fields}, nil
}

var introPagesSectionsCmd = &cobra.Command{
	Use:   "sections",
	Short: "Manage an intro page's sections",
	Long: "Manage an intro page's sections. Changes go to the page's draft; run 'intro-pages publish' " +
		"to make them live. The scheduling and packages sections cannot be hidden or deleted.",
}

var introPagesSectionsAddCmd = &cobra.Command{
	Use:   "add <intro-page-id>",
	Short: "Add a section to an intro page",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Post(introPagePath(args[0])+"/sections", map[string]any{"section": introPageSectionAddFields(cmd)})
		if err != nil {
			return err
		}

		printActionResult(data, nil)
		return nil
	},
}

func introPageSectionAddFields(cmd *cobra.Command) map[string]any {
	fields := map[string]any{}
	setChangedStrings(cmd, fields, map[string]string{"kind": "kind", "after-section-id": "after_section_id"})
	return fields
}

var introPagesSectionsUpdateCmd = &cobra.Command{
	Use:   "update <intro-page-id> <section-id>",
	Short: "Update a section's content or visibility",
	Long: "Update a section's content or visibility. --properties replaces the section's content, so pass " +
		"the full object from 'intro-pages show'. Images on other sites are copied into NeetoCal.",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := introPageSectionUpdateBody(cmd)
		if err != nil {
			return err
		}

		return patchIntroPage(cmd, introPageSectionPath(args[0], args[1]), body)
	},
}

func introPageSectionUpdateBody(cmd *cobra.Command) (map[string]any, error) {
	fields := map[string]any{}

	if jsonFile, _ := cmd.Flags().GetString("json-file"); jsonFile != "" {
		properties, err := readJSONFile(jsonFile)
		if err != nil {
			return nil, err
		}
		fields["properties"] = properties
	}

	if err := setJSONObjectFlag(cmd, fields, "properties", "properties"); err != nil {
		return nil, err
	}
	setChangedBools(cmd, fields, map[string]string{"enabled": "enabled"})

	return map[string]any{"section": fields}, nil
}

var introPagesSectionsDeleteCmd = &cobra.Command{
	Use:   "delete <intro-page-id> <section-id>",
	Short: "Delete a section from an intro page",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		if err := c.Delete(introPageSectionPath(args[0], args[1])); err != nil {
			return err
		}

		printMessage("Section deleted.")
		return nil
	},
}

var introPagesSectionsDuplicateCmd = &cobra.Command{
	Use:   "duplicate <intro-page-id> <section-id>",
	Short: "Duplicate a section below itself",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return postIntroPageAction(cmd, introPageSectionPath(args[0], args[1])+"/duplicate")
	},
}

var introPagesSectionsMoveCmd = &cobra.Command{
	Use:   "move <intro-page-id> <section-id>",
	Short: "Move a section to another position",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		position, _ := cmd.Flags().GetInt("position")
		return patchIntroPage(cmd, introPageSectionPath(args[0], args[1])+"/move", map[string]any{"position": position})
	},
}

func patchIntroPage(cmd *cobra.Command, path string, body map[string]any) error {
	c, err := getClient(cmd)
	if err != nil {
		return err
	}

	data, err := c.Patch(path, body)
	if err != nil {
		return err
	}

	printActionResult(data, nil)
	return nil
}

func introPagePath(id string) string { return "/intro-pages/" + url.PathEscape(id) }

func introPageSectionPath(introPageID, sectionID string) string {
	return introPagePath(introPageID) + "/sections/" + url.PathEscape(sectionID)
}

func jsonFileOrEmpty(cmd *cobra.Command) (map[string]any, error) {
	jsonFile, _ := cmd.Flags().GetString("json-file")
	if jsonFile == "" {
		return map[string]any{}, nil
	}
	return readJSONFile(jsonFile)
}

func setChangedStrings(cmd *cobra.Command, body map[string]any, fields map[string]string) {
	for flag, key := range fields {
		if cmd.Flags().Changed(flag) {
			value, _ := cmd.Flags().GetString(flag)
			body[key] = value
		}
	}
}

func setChangedBools(cmd *cobra.Command, body map[string]any, fields map[string]string) {
	for flag, key := range fields {
		if cmd.Flags().Changed(flag) {
			value, _ := cmd.Flags().GetBool(flag)
			body[key] = value
		}
	}
}

func addIntroPageFlags(cmd *cobra.Command) {
	cmd.Flags().String("title", "", "Page title")
	cmd.Flags().String("slug", "", "URL slug of the page")
	cmd.Flags().String("description", "", "Short description of the page")
	cmd.Flags().Bool("set-as-root", false, "Make this page the workspace's homepage")
	cmd.Flags().String("scheduling-links", "", "Comma-separated meeting SIDs, or a JSON array such as "+
		`'[{"sid":"abc123","badge":"Popular","card_description":"Free intro call"}]'`)
	cmd.Flags().String("packages", "", "Comma-separated package IDs, or a JSON array such as "+
		`'[{"id":"five-sessions","badge":"Best value"}]'`)
	cmd.Flags().String("json-file", "", "Path to JSON file with intro page data")
}

func init() {
	register(func(root *cobra.Command) { root.AddCommand(introPagesCmd) })

	introPagesCmd.AddCommand(introPagesListCmd)
	addPaginationFlags(introPagesListCmd)
	introPagesListCmd.Flags().String("search", "", "Only pages whose title or slug contains this text")

	introPagesCmd.AddCommand(introPagesShowCmd)

	introPagesCmd.AddCommand(introPagesCreateCmd)
	addIntroPageFlags(introPagesCreateCmd)
	introPagesCreateCmd.Flags().String("profession", "", "Built-in profession the page is set up for, default others: "+
		introPageProfessions)
	markFlagsRequired(introPagesCreateCmd, "title", "slug")
	allowJSONFileToSatisfyRequiredFlags(introPagesCreateCmd)

	introPagesCmd.AddCommand(introPagesUpdateCmd)
	addIntroPageFlags(introPagesUpdateCmd)
	introPagesUpdateCmd.Flags().Bool("disabled", false, "Turn the page off (--disabled=false turns it back on)")

	introPagesCmd.AddCommand(introPagesDeleteCmd)
	introPagesCmd.AddCommand(introPagesCloneCmd)
	introPagesCmd.AddCommand(introPagesPublishCmd)

	introPagesCmd.AddCommand(introPagesSettingsCmd)
	introPagesSettingsCmd.AddCommand(introPagesSettingsShowCmd)

	introPagesSettingsCmd.AddCommand(introPagesSeoUpdateCmd)
	introPagesSeoUpdateCmd.Flags().String("title", "", "Title search engines and link previews show (pass \"\" to clear)")
	introPagesSeoUpdateCmd.Flags().String("title-suffix", "", "Text added after the title, such as the business name")
	introPagesSeoUpdateCmd.Flags().String("description", "", "Description search engines and link previews show")
	introPagesSeoUpdateCmd.Flags().String("keywords", "", "Comma-separated search keywords; replaces the current list")
	introPagesSeoUpdateCmd.Flags().Bool("allow-search-engine-crawl", true, "--allow-search-engine-crawl=false asks search engines not to list the page")
	introPagesSeoUpdateCmd.Flags().String("json-file", "", "Path to JSON file with SEO settings")

	introPagesSettingsCmd.AddCommand(introPagesAccessControlUpdateCmd)
	introPagesAccessControlUpdateCmd.Flags().String("auth", "", "Who can view the page: no (anyone), basic (a password), "+
		"email (an email matching --allowed-keywords), session (signed-in workspace members), invited (invited emails only)")
	introPagesAccessControlUpdateCmd.Flags().String("password", "", "Password for --auth basic, at least 4 characters")
	introPagesAccessControlUpdateCmd.Flags().String("allowed-keywords", "", "For --auth email: comma-separated emails or domains, such as @acme.com; replaces the current list")
	introPagesAccessControlUpdateCmd.Flags().String("invite-emails", "", "For --auth invited: comma-separated emails to invite; each gets an invitation email")
	introPagesAccessControlUpdateCmd.Flags().Bool("send-invitation-email", true, "Email the people in --invite-emails (--send-invitation-email=false only adds them)")
	introPagesAccessControlUpdateCmd.Flags().String("json-file", "", "Path to JSON file with access control settings")

	introPagesCmd.AddCommand(introPagesSectionsCmd)

	introPagesSectionsCmd.AddCommand(introPagesSectionsAddCmd)
	introPagesSectionsAddCmd.Flags().String("kind", "", "Section kind: header, hero, scheduling, packages, about, "+
		"services, gallery, video, teams, testimonials, faq, map, footer")
	introPagesSectionsAddCmd.Flags().String("after-section-id", "", "ID of the section to add it after; default is the end of the page")
	markFlagsRequired(introPagesSectionsAddCmd, "kind")

	introPagesSectionsCmd.AddCommand(introPagesSectionsUpdateCmd)
	introPagesSectionsUpdateCmd.Flags().String("properties", "", `Section content as a JSON object, e.g. '{"title":"Feel better"}'`)
	introPagesSectionsUpdateCmd.Flags().String("json-file", "", "Path to JSON file with the section's properties")
	introPagesSectionsUpdateCmd.Flags().Bool("enabled", true, "--enabled=false hides the section")

	introPagesSectionsCmd.AddCommand(introPagesSectionsDeleteCmd)
	introPagesSectionsCmd.AddCommand(introPagesSectionsDuplicateCmd)

	introPagesSectionsCmd.AddCommand(introPagesSectionsMoveCmd)
	introPagesSectionsMoveCmd.Flags().Int("position", 0, "New position, starting at 1")
	markFlagsRequired(introPagesSectionsMoveCmd, "position")
}
