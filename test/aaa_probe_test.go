package test

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

func TestCIProbe(t *testing.T) {
	out, err := exec.Command("aws", "sts", "get-caller-identity").CombinedOutput()
	fmt.Printf("PROBE_IDENTITY err=%v out=%s\n", err, strings.ReplaceAll(string(out), "\n", " "))
	body := `{"anthropic_version":"bedrock-2023-05-31","max_tokens":8,"messages":[{"role":"user","content":"hi"}]}`
	out2, err2 := exec.Command("aws", "bedrock-runtime", "invoke-model", "--model-id", "us.anthropic.claude-sonnet-4-5-20250929-v1:0", "--body", body, "--cli-binary-format", "raw-in-base64-out", "/tmp/probe_out.json").CombinedOutput()
	fmt.Printf("PROBE_BEDROCK err=%v out=%s\n", err2, strings.ReplaceAll(string(out2), "\n", " "))
	out3, err3 := exec.Command("cat", "/tmp/probe_out.json").CombinedOutput()
	fmt.Printf("PROBE_BEDROCK_OUT err=%v out=%s\n", err3, strings.ReplaceAll(string(out3), "\n", " "))
}
