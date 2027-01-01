package gitw

// Clone copies the latest commit of the repository at url (of branch, "" its
// default one) into dir, which mustn't exist, and says which commit it is.
// Its history, submodules and Git LFS files aren't fetched, and nothing of
// it runs: a clone brings no hooks.
func Clone(url, branch, dir string) (commit string, err error) {
	args := []string{"-c", "filter.lfs.smudge=", "-c", "filter.lfs.required=false", "clone", "--quiet", "--depth", "1"}
	if branch != "" {
		args = append(args, "--branch="+branch) // = form: a name starting with - stays a name
	}
	if _, err := runFor(netTimeout, "", append(args, "--", url, dir)...); err != nil {
		return "", err
	}
	return run(dir, "rev-parse", "HEAD")
}
