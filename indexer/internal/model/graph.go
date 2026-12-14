package model

// RepoNode maps 1:1 to WORLD-OF-METARANG/task-hub/schema/architecture-graph.json (v2.0.0)
type RepoNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Layer string `json:"layer"` // core | edge | external | repos
	Group string `json:"group"`
	Role  string `json:"role"`
}

// RepoEdge maps 1:1 to WORLD-OF-METARANG/task-hub/schema/architecture-graph.json (v2.0.0)
type RepoEdge struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Cycle    string `json:"cycle"`    // task | ci | xp | self-healing | runtime | ai-qa | dokploy | i18n
	Protocol string `json:"protocol"` // e.g. 'REST/gRPC', 'ABI Export', 'CodeGraphRPC'
}

type ArchitectureGraphV2 struct {
	SchemaVersion string     `json:"schema_version"`
	Organization  string     `json:"organization"`
	Nodes         []RepoNode `json:"nodes"`
	Edges         []RepoEdge `json:"edges"`
}

type Symbol struct {
	ID            string `json:"id"`
	RepoID        string `json:"repo_id"`
	FilePath      string `json:"file_path"`
	Name          string `json:"name"`
	QualifiedName string `json:"qualified_name"`
	Kind          string `json:"kind"` // func | type | grpc_service | grpc_rpc | solidity_contract | ts_export | openapi_op
	Language      string `json:"language"`
	Signature     string `json:"signature"`
	Docstring     string `json:"docstring"`
	StartLine     int    `json:"start_line"`
	EndLine       int    `json:"end_line"`
}

type Edge struct {
	SourceID     string  `json:"source_id"`
	TargetID     string  `json:"target_id"`
	SourceRepo   string  `json:"source_repo"`
	TargetRepo   string  `json:"target_repo"`
	SourceFile   string  `json:"source_file"`
	TargetFile   string  `json:"target_file"`
	RelationType string  `json:"relation_type"` // calls | implements_proto | consumes_abi | calls_openapi | imports_pkg
	Tier         int     `json:"tier"`          // 1=gRPC/Proto, 2=Solidity/ABI, 3=REST/OpenAPI, 4=Package
	Confidence   float64 `json:"confidence"`
}
