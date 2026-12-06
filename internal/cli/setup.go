package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/MarkOne-dev/pkt-git/internal/cli/ui"
	"github.com/MarkOne-dev/pkt-git/internal/config"
	"github.com/MarkOne-dev/pkt-git/internal/i18n"
	"github.com/MarkOne-dev/pkt-git/internal/skills"
)

func newSetupCmd() *cobra.Command {
	var nonInteractive bool

	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Interactive setup wizard for language, Git identity, and agent skills",
		Example: "  pkt setup                    # launch interactive setup wizard\n" +
			"  pkt setup --non-interactive  # apply defaults and sync skills without prompts",
		Args: exactArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()

			lang := i18n.CurrentLanguage()
			if lang == "" {
				lang = "en"
			}
			gitName := readGlobalGitConfig("user.name")
			gitEmail := readGlobalGitConfig("user.email")
			syncSkills := true

			if !nonInteractive && IsInteractiveFunc(out) {
				form := huh.NewForm(
					huh.NewGroup(
						huh.NewSelect[string]().
							Title("Interface language / Idioma").
							Options(
								huh.NewOption("English (en)", "en"),
								huh.NewOption("Español (es)", "es"),
							).
							Value(&lang),
						huh.NewInput().
							Title("Git author name").
							Placeholder("Jane Doe").
							Value(&gitName).
							Validate(func(v string) error {
								if strings.TrimSpace(v) == "" {
									return errors.New("name cannot be empty")
								}
								return nil
							}),
						huh.NewInput().
							Title("Git author email").
							Placeholder("jane@example.com").
							Value(&gitEmail).
							Validate(func(v string) error {
								trimmed := strings.TrimSpace(v)
								if trimmed == "" || !strings.Contains(trimmed, "@") {
									return errors.New("enter a valid email address")
								}
								return nil
							}),
						huh.NewConfirm().
							Title("Sync bundled AI agent skills (Claude, Gemini, OpenCode)?").
							Value(&syncSkills),
					),
				)
				if ui.ColorEnabled(out) {
					form = form.WithTheme(huh.ThemeCharm())
				} else {
					form = form.WithTheme(huh.ThemeBase())
				}

				if err := form.Run(); err != nil {
					if errors.Is(err, huh.ErrUserAborted) {
						ui.Info(out, "setup cancelled")
						return nil
					}
					return err
				}
			}

			if err := setGlobalGitConfig(config.GitConfigLanguage, lang); err != nil {
				ui.Warning(out, "could not save language preference: %v", err)
			} else {
				ui.Success(out, "language set to %s", lang)
			}

			if trimmed := strings.TrimSpace(gitName); trimmed != "" {
				if err := setGlobalGitConfig("user.name", trimmed); err != nil {
					ui.Warning(out, "could not save git user.name: %v", err)
				} else {
					ui.Success(out, "git user.name = %s", trimmed)
				}
			}
			if trimmed := strings.TrimSpace(gitEmail); trimmed != "" {
				if err := setGlobalGitConfig("user.email", trimmed); err != nil {
					ui.Warning(out, "could not save git user.email: %v", err)
				} else {
					ui.Success(out, "git user.email = %s", trimmed)
				}
			}

			if syncSkills {
				home, err := os.UserHomeDir()
				if err != nil {
					return fmt.Errorf("setup: locate home directory: %w", err)
				}
				results, err := skills.Install(home)
				if err != nil {
					ui.Warning(out, "some agent skills failed to sync: %v", err)
				} else {
					ui.Success(out, "synced agent skills (%d target(s))", len(results))
				}
			}

			fmt.Fprintln(out, "Next: run 'pkt init' in your lab folder, or 'pkt doctor' to verify your environment.")
			return nil
		},
	}

	cmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "run without interactive prompts")
	return cmd
}

func readGlobalGitConfig(key string) string {
	out, err := exec.Command("git", "config", "--global", "--get", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func setGlobalGitConfig(key, value string) error {
	return exec.Command("git", "config", "--global", key, value).Run()
}
