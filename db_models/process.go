package db_models

import (
	"time"

	"github.com/MrSametBurgazoglu/enterprise/models"
	"github.com/google/uuid"
)

const ProcessName = "process"

func Process() *models.Table {
	idField := models.UUIDField("ID").DefaultFunc(uuid.New)
	tb := &models.Table{
		Fields: []models.FieldI{
			idField,
			models.StringField("ServiceName"),
			models.StringField("Name").SetNillable(),
			models.StringField("Host"),
			models.EnumField("ProcessType", []string{"endpoint", "internal"}),
			models.JSONField("Tags"),
			models.JSONField("Extra"),
			models.TimeField("CreatedAt").DefaultFunc(time.Now),
			models.TimeField("UpdatedAt").DefaultFunc(time.Now),
		},
		Relations: []*models.Relation{
			models.OneToMany(SpanName, "ID", "process_id"),
		},
	}
	tb.SetTableName(ProcessName)
	tb.SetIDField(idField)
	return tb
}
