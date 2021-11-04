package audit_log

type AuditLog struct {
	ID int `json:"id"`
	Action string `json:"action"`
	ActorId int `json:"actor_id"`
	Target string `json:"target"`
}
