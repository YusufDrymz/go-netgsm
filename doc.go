// Package netgsm is an idiomatic Go client for the NetGSM SMS REST API (v2).
//
// It targets https://api.netgsm.com.tr/sms/rest/v2 with HTTP Basic auth, turns
// NetGSM's numeric result codes into typed errors you can match with errors.Is,
// and is fully testable through an injectable *http.Client. The only dependency
// is the standard library (testify is used for tests).
package netgsm
