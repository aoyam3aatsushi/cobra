func (c *Command) AddCommand(cmds ...*Command) {
	for _, cmd := range cmds {
		cmd.parent = c
		// Deduplicate aliases
		cmd.Aliases = uniqueStrings(cmd.Aliases)
		c.commands = append(c.commands, cmd)
		c.commands = append(c.commands, cmd.commands...)
	}
}

func uniqueStrings(s []string) []string {
	keys := make(map[string]bool)
	list := []string{}
	for _, entry := range s {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}
	return list
}