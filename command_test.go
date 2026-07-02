func TestDuplicateAliases(t *testing.T) {
	rootCmd := &Command{Use: "app"}
	subCmd := &Command{
		Use:     "info",
		Aliases: []string{"status", "status"},
	}
	rootCmd.AddCommand(subCmd)

	if len(subCmd.Aliases) != 1 || subCmd.Aliases[0] != "status" {
		t.Errorf("Expected 1 unique alias, got %v", subCmd.Aliases)
	}
}