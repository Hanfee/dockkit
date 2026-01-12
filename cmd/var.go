package cmd

var (
	dockerfile      string
	settingFile     string
	image           string
	contextDir      string
	removeAfterPush bool = true
	useSkopeo       bool
	pullWithPush    bool
	buildWithPush   bool
)
