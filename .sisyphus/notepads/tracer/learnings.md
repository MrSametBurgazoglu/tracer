# Learnings

## 2026-04-17 Session Start
- Enterprise ORM: Code-gen based, active record pattern, pgxpool
- ORM model pattern: function returning *models.Table with fields, relations, indexes
- ORM CRUD: NewModel(ctx, db) → Set*() → Create()/Get()/Update()/Delete()
- ORM filters: model.Where(model.IsFieldEqual(value))
- ORM relations: ManyToOne, OneToMany, ManyToMany
- ORM errors: client.NotFoundError for missing records
- gRPC auth: metadata.FromIncomingContext, x-api-key header
- Cache: map[string]CacheItem + sync.RWMutex, lazy TTL + background cleanup
