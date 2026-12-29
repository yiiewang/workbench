package server

import (
	"github.com/yiiewang/workbench/internal/pipeline"
	"github.com/yiiewang/workbench/internal/workflow"
)

func workflowToPipeline(def workflow.Definition) pipeline.Definition {
	out := pipeline.Definition{Name: def.Name, AllowWrite: def.AllowWrite}
	for _, s := range def.Steps {
		out.Steps = append(out.Steps, pipeline.Step{
			ID: s.ID, Uses: s.Uses, Needs: s.Needs, When: s.When,
			If: s.If, Retry: s.Retry, With: s.With,
		})
	}
	return out
}

func pipelineToWorkflow(def pipeline.Definition) workflow.Definition {
	out := workflow.Definition{Name: def.Name, AllowWrite: def.AllowWrite}
	for _, s := range def.Steps {
		out.Steps = append(out.Steps, workflow.Step{
			ID: s.ID, Uses: s.Uses, Needs: s.Needs, When: s.When,
			If: s.If, Retry: s.Retry, With: s.With,
		})
	}
	return out
}

func newWorkflowService(s *Server) *workflow.Service {
	if s == nil || s.db == nil {
		return nil
	}
	return workflow.NewService(s.db,
		func(def workflow.Definition) error {
			return s.validateAIJobDefinition(workflowToPipeline(def))
		},
		func(def workflow.Definition) []string {
			return definitionWarnings(workflowToPipeline(def))
		},
		true,
	)
}
