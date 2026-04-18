package db_models

import (
	"time"

	"github.com/MrSametBurgazoglu/enterprise/models"
	"github.com/google/uuid"
)

const SpanName = "span"

func Span() *models.Table {
	idField := models.UUIDField("ID").DefaultFunc(uuid.New)
	tb := &models.Table{
		Fields: []models.FieldI{
			idField,
			models.StringField("TraceID"),
			models.StringField("SpanID"),
			models.StringField("ParentSpanID").SetNillable(),
			models.StringField("Operation"),
			models.StringField("Name").SetNillable(),
			models.EnumField("SpanType", []string{"internal", "database", "internal-service", "middleware", "external-service"}),
			models.TimeField("StartTime"),
			models.IntField("DurationNs"),
			models.JSONField("Tags"),
			models.JSONField("Logs"),
			models.JSONField("Extra"),
			models.UUIDField("ProcessID"),
			models.TimeField("CreatedAt").DefaultFunc(time.Now),
		},
		Relations: []*models.Relation{
			models.ManyToOne(ProcessName, idField.DBName, "process_id"),
		},
	}
	tb.SetTableName(SpanName)
	tb.SetIDField(idField)
	tb.AddIndex("trace_id_index", "trace_id")
	tb.AddIndex("span_id_index", "span_id")
	return tb
}
