package core

func CanAccess(ownerID, requesterID string) bool {
	return ownerID != "" && ownerID == requesterID
}
