package commands

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/leftier/jj-stack/internal/config"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration for the repository",
	Long:  `Creates a .jj-stack.toml configuration file in the current repository.`,
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("🔧 jj-stack configuration setup")
	fmt.Println()

	// Prompt for Bitbucket URL
	fmt.Print("Bitbucket URL (e.g., https://bitbucket.company.com): ")
	baseURL, _ := reader.ReadString('\n')
	baseURL = strings.TrimSpace(baseURL)

	// Prompt for project key
	fmt.Print("Project key (e.g., MYPROJECT): ")
	project, _ := reader.ReadString('\n')
	project = strings.TrimSpace(project)

	// Prompt for repository slug
	fmt.Print("Repository slug (e.g., myrepo): ")
	repo, _ := reader.ReadString('\n')
	repo = strings.TrimSpace(repo)

	// Prompt for trunk branch
	fmt.Print("Trunk branch [master]: ")
	trunk, _ := reader.ReadString('\n')
	trunk = strings.TrimSpace(trunk)
	if trunk == "" {
		trunk = "master"
	}

	cfg := config.Config{
		Bitbucket: config.BitbucketConfig{
			BaseURL:    baseURL,
			Project:    project,
			Repository: repo,
		},
		Defaults: config.DefaultsConfig{
			Trunk:        trunk,
			MaxStackSize: 5,
		},
	}

	if err := config.Save(cfg, ".jj-stack.toml"); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println()
	fmt.Println("✅ Created .jj-stack.toml")
	fmt.Println()
	fmt.Println("📋 Next steps:")
	fmt.Println("1. Set your Bitbucket token:")
	fmt.Println("   export BITBUCKET_TOKEN=your_personal_access_token")
	fmt.Println()
	fmt.Println("2. Add jj alias to ~/.config/jj/config.toml:")
	fmt.Println(`   [aliases]`)
	fmt.Println(`   stack = ["util", "exec", "--", "jj-stack"]`)
	fmt.Println()
	fmt.Println("3. Use: jj stack status")

	return nil
}
