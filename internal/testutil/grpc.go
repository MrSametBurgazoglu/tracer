package testutil

// Note: gRPC test server helper is not implemented here because the gRPC handlers
// (IngestService, QueryService) are in the cmd/ package which is the main package
// and cannot be imported by internal/testutil. For testing gRPC endpoints,
// tests should use the HTTP test server (NewTestServer) instead, or implement
// gRPC handlers directly in the test files if needed.
