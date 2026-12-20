package schema

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AsyncMediaTask holds the schema definition for asynchronous multimodal generation tasks
// (video / audio / image).
type AsyncMediaTask struct {
	ent.Schema
}

func (AsyncMediaTask) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "async_media_tasks"},
	}
}

func (AsyncMediaTask) Fields() []ent.Field {
	return []ent.Field{
		field.String("task_id").
			MaxLen(64).
			NotEmpty().
			Unique().
			Immutable(),
		field.String("upstream_task_id").
			MaxLen(128).
			Default(""),
		field.String("idempotency_key").
			MaxLen(255).
			Optional().
			Nillable(),
		field.String("media_type").
			MaxLen(16).
			NotEmpty(),
		field.String("platform").
			MaxLen(50).
			NotEmpty(),
		field.String("model").
			MaxLen(128).
			NotEmpty(),
		field.String("upstream_model").
			MaxLen(128).
			Default(""),
		field.Int64("user_id"),
		field.Int64("api_key_id").
			Default(0),
		field.Int64("group_id").
			Optional().
			Nillable(),
		field.Int64("account_id").
			Optional().
			Nillable(),
		field.String("status").
			MaxLen(32).
			Default(domain.AsyncTaskStatusQueued),
		field.Int("progress").
			Default(0),
		field.String("request_endpoint").
			MaxLen(128).
			Default(""),
		field.JSON("request_summary", map[string]any{}).
			Default(func() map[string]any { return map[string]any{} }).
			SchemaType(map[string]string{dialect.Postgres: "jsonb"}),
		field.Bool("has_video_input").
			Default(false),
		field.Float("input_video_duration_seconds").
			Default(0).
			SchemaType(map[string]string{dialect.Postgres: "decimal(12,3)"}),
		field.Int("input_image_count").
			Default(0),
		field.Int("requested_duration_seconds").
			Default(0),
		field.Float("actual_duration_seconds").
			Default(0).
			SchemaType(map[string]string{dialect.Postgres: "decimal(12,3)"}),
		field.Int("billing_seconds").
			Default(0),
		field.String("billing_rule").
			MaxLen(32).
			Default(""),
		field.Float("unit_price").
			Default(0).
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("rate_multiplier").
			Default(1.0).
			SchemaType(map[string]string{dialect.Postgres: "decimal(10,4)"}),
		field.Float("hold_amount").
			Default(0).
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.Float("actual_cost").
			Default(0).
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}),
		field.String("billing_status").
			MaxLen(20).
			Default(domain.AsyncTaskBillingStatusNone),
		field.String("delivery_mode").
			MaxLen(32).
			Default(domain.AsyncArtifactDeliveryModePassthrough),
		field.JSON("artifact_urls", []domain.AsyncMediaArtifact{}).
			Default(func() []domain.AsyncMediaArtifact { return []domain.AsyncMediaArtifact{} }).
			SchemaType(map[string]string{dialect.Postgres: "jsonb"}),
		field.JSON("upstream_artifact_urls", []domain.AsyncMediaArtifact{}).
			Default(func() []domain.AsyncMediaArtifact { return []domain.AsyncMediaArtifact{} }).
			SchemaType(map[string]string{dialect.Postgres: "jsonb"}),
		field.JSON("upstream_response", map[string]any{}).
			Optional().
			SchemaType(map[string]string{dialect.Postgres: "jsonb"}),
		field.String("error_code").
			MaxLen(128).
			Default(""),
		field.String("error_message").
			Default("").
			SchemaType(map[string]string{dialect.Postgres: "text"}),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("completed_at").
			Optional().
			Nillable().
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (AsyncMediaTask) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "idempotency_key").
			Unique().
			StorageKey("async_media_tasks_user_idempotency_key_uq").
			Annotations(entsql.IndexWhere("idempotency_key IS NOT NULL AND idempotency_key <> ''")),
		index.Fields("status"),
		index.Fields("status", "updated_at"),
		index.Fields("media_type"),
		index.Fields("user_id", "created_at"),
		index.Fields("account_id"),
		index.Fields("created_at"),
	}
}
