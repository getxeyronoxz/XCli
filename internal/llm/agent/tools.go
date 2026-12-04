package agent

import (
	"context"

	"github.com/getxeyronoxz/xcli/internal/history"
	"github.com/getxeyronoxz/xcli/internal/llm/tools"
	"github.com/getxeyronoxz/xcli/internal/lsp"
	"github.com/getxeyronoxz/xcli/internal/permission"
)

func AgentTools(
	permissions permission.Service,
	history history.Service,
	lspClients map[string]*lsp.Client,
) []tools.BaseTool {
	ctx := context.Background()
	otherTools := GetMcpTools(ctx, permissions)
	if len(lspClients) > 0 {
		otherTools = append(otherTools, tools.NewDiagnosticsTool(lspClients))
	}
	return append(
		[]tools.BaseTool{
			tools.NewBashTool(permissions),
			tools.NewEditTool(lspClients, permissions, history),
			tools.NewFetchTool(permissions),
			tools.NewGlobTool(),
			tools.NewGrepTool(),
			tools.NewLsTool(),
			tools.NewSourcegraphTool(),
			tools.NewViewTool(lspClients),
			tools.NewPatchTool(lspClients, permissions, history),
			tools.NewWriteTool(lspClients, permissions, history),
		}, otherTools...,
	)
}
