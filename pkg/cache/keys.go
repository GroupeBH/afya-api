package cache

import "fmt"

func PatientKey(patientID string) string {
	return fmt.Sprintf("patient:%s", patientID)
}

func PatientByUserKey(userID string) string {
	return fmt.Sprintf("patient:user:%s", userID)
}

func RateLimitKey(subject, route, bucket string) string {
	return fmt.Sprintf("rate_limit:%s:%s:%s", route, subject, bucket)
}

func AccessBlacklistKey(jti string) string {
	return fmt.Sprintf("access_blacklist:%s", jti)
}

func RefreshSessionKey(sessionID string) string {
	return fmt.Sprintf("refresh_session:%s", sessionID)
}
