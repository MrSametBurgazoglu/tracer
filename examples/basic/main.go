package main

import (
	"time"

	"github.com/MrSametBurgazoglu/tracer/client"
)

func main() {
	tracer, err := client.NewTracer(client.NewEndpointConfig(
		"example-service",
		"http://localhost:8080",
		"GET",
	))
	if err != nil {
		panic(err)
	}
	defer tracer.Close()

	db := tracer.StartDatabaseSpan("postgresql", "SELECT * FROM users")
	time.Sleep(20 * time.Millisecond)
	db.SetRowsAffected(42)
	db.Finish()

	internal := tracer.StartInternalServiceSpan("user-service", "GetUserProfile")
	time.Sleep(10 * time.Millisecond)

	// Child span inside internal-service span
	childDB := tracer.StartChildDatabaseSpan(internal, "postgresql", "SELECT profile FROM users WHERE id = $1")
	time.Sleep(5 * time.Millisecond)
	childDB.SetRowsAffected(1)
	childDB.Finish()

	// Another child span inside internal-service span
	childExt := tracer.StartChildExternalServiceSpan(internal, "avatar-service", "https://avatars.example.com/user/42")
	time.Sleep(8 * time.Millisecond)
	childExt.SetMethod("GET")
	childExt.SetStatusCode(200)
	childExt.Finish()

	internal.SetStatusCode(200)
	internal.SetExtra(map[string]interface{}{
		"response_time_ms": 23,
		"cache_hit":        false,
	})
	internal.AddLog("Processing complete", map[string]string{"user_count": "42"})
	internal.Finish()

	mw := tracer.StartMiddlewareSpan("auth-middleware")
	time.Sleep(5 * time.Millisecond)
	mw.SetLayer("security")
	mw.Finish()

	time.Sleep(6 * time.Second)

	println("Traces sent successfully!")
}
