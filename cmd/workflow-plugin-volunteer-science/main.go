// Command workflow-plugin-volunteer-science runs as an external workflow plugin
// and exposes volunteer science provider catalog metadata.
package main

import (
	"github.com/GoCodeAlone/workflow-plugin-volunteer-science/internal"
	sdk "github.com/GoCodeAlone/workflow/plugin/external/sdk"
)

func main() {
	sdk.Serve(internal.NewPlugin(),
		sdk.WithBuildVersion(sdk.ResolveBuildVersion(internal.Version)),
	)
}
