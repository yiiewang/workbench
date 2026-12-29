package business

import "context"

type BusinessDefinition struct {
	ID, Name, Description, CurrentVersionID, PublishedVersionID, Status string
	OrgID, UserID, CreatedBy                                            int64
	CreatedAt, UpdatedAt                                                string
}

type BusinessVersion struct {
	ID, DefinitionID, DefinitionJSON, Checksum, Status, PublishedAt string
	Version, CreatedBy                                              int64
	CreatedAt, UpdatedAt                                            string
}

type Record struct {
	ID, DefinitionID, DefinitionVersionID, EntityKey, State, DataJSON string
	OrgID, UserID, Version                                            int64
	CreatedAt, UpdatedAt                                              string
}

type DomainEvent struct {
	ID, Type, SubjectType, SubjectID, PayloadJSON, Actor, CausationID, OccurredAt string
	OrgID, UserID                                                                 int64
	WorkflowID, ExecutionID                                                       string
}

type RecordEvent struct {
	ID, DefinitionID, RecordID, Type, FromState, ToState, PayloadJSON, Actor, CausationID, OccurredAt string
	OrgID, UserID                                                                                     int64
}

type Store interface {
	CreateDraft(ctx context.Context, orgID, userID int64, def BusinessDefinition, ver BusinessVersion, evt DomainEvent) (BusinessDefinition, BusinessVersion, error)
	InsertVersion(ctx context.Context, orgID, userID int64, defID string, ver BusinessVersion, evt DomainEvent) (BusinessVersion, error)
	MarkValidated(ctx context.Context, orgID, userID int64, defID, versionID string, evt DomainEvent) (BusinessVersion, error)
	Publish(ctx context.Context, orgID, userID int64, defID, versionID string, evt DomainEvent) (BusinessDefinition, BusinessVersion, error)
	GetDefinition(ctx context.Context, orgID, userID int64, defID string) (BusinessDefinition, error)
	ListDefinitions(ctx context.Context, orgID, userID int64, limit int) ([]BusinessDefinition, error)
	GetVersion(ctx context.Context, orgID, userID int64, versionID string) (BusinessVersion, error)
	ListVersions(ctx context.Context, orgID, userID int64, defID string) ([]BusinessVersion, error)
	InsertRecord(ctx context.Context, orgID, userID int64, defID, versionID, entityKey, initialState, dataJSON string, evt RecordEvent) (Record, error)
	UpdateRecord(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, dataJSON, expectedState string, evt RecordEvent) (Record, error)
	ApplyTransition(ctx context.Context, orgID, userID int64, id string, expectedVersion int64, action, dataJSON string, evt RecordEvent) (Record, error)
	GetRecord(ctx context.Context, orgID, userID int64, id string) (Record, error)
	ListRecords(ctx context.Context, orgID, userID int64, defID string, limit int) ([]Record, error)
	ListRecordEvents(ctx context.Context, orgID, userID int64, recordID string, limit int) ([]RecordEvent, error)
}
