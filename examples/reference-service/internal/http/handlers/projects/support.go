package projects

import (
	"example.com/projectsvc/internal/domain"
	"example.com/projectsvc/internal/http/schemas"
)

func toProject(p domain.Project) schemas.Project {
	related := make([]schemas.ProjectID, len(p.RelatedIDs))
	for i, id := range p.RelatedIDs {
		related[i] = schemas.ProjectID(id)
	}
	return schemas.Project{
		ID:         schemas.ProjectID(p.ID),
		Name:       p.Name,
		Budget:     p.Budget,
		RelatedIDs: related,
		CreatedAt:  p.CreatedAt,
	}
}

func fromProjectIDs(ids []schemas.ProjectID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = string(id)
	}
	return out
}
