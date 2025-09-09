package commands

import (
	"fmt"
	"github.com/feralonsomaccari/my-cli-tools/utils"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func OpenRepository() {
	repoUrl, err := exec.Command("git", "remote", "get-url", "origin").CombinedOutput()
	if err != nil {
		fmt.Println("Errors:", err)
		return
	}

	formattedUrl := utils.SshToHttps(string(repoUrl))

	exec.Command("open", formattedUrl).Start()
}

func OpenPR() {
	repoUrl, err := exec.Command("git", "remote", "get-url", "origin").CombinedOutput()
	if err != nil {
		fmt.Print("Errors:", err)
		return
	}

	branchName, err := exec.Command("git", "branch", "--show-current").CombinedOutput()
	if err != nil {
		fmt.Print("Errors:", err)
		return
	}

	formattedUrl := utils.SshToHttps(string(repoUrl))
	branchUrl := formattedUrl + "/pull/" + strings.TrimSpace(string(branchName))

	exec.Command("open", branchUrl).Start()
}

func OpenJira() {
	jiraDir := os.Getenv("W_JIRA_DIR")
	if jiraDir == "" {
		jiraDir = ""
	}
	exec.Command("open", jiraDir).Start()
}

func OpenPAAS() {
	paasDir := os.Getenv("W_PAAS_DIR")
	if paasDir == "" {
		paasDir = ""
	}

	repoUrl, err := exec.Command("git", "remote", "get-url", "origin").CombinedOutput()
	if err != nil {
		fmt.Print("Errors:", err)
		return
	}

	repoName := strings.TrimSuffix(filepath.Base(strings.TrimSpace(string(repoUrl))), ".git")
	paasUrl := fmt.Sprintf("%s%s/stacks", paasDir, strings.ToLower(repoName))

	exec.Command("open", paasUrl).Start()
}
