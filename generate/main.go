package main

import (
	"github.com/MrSametBurgazoglu/enterprise/generate"
	"github.com/MrSametBurgazoglu/tracer/db_models"
)

func main() {
	generate.Models(
		db_models.Process(),
		db_models.Span(),
	)
}
