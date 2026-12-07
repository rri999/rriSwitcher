package steam

// ClientRoot resolves the same local installation used by SwapToAccount.
func ClientRoot() (string, error) {
	root, err := installRoot()
	if err != nil {
		return "", err
	}
	return accountsRoot(root), nil
}
