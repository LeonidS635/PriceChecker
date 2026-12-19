package dasi

const (
	baseURL     = "https://store.dasi.com"
	profilePath = "/myprofile"
	profileURL  = baseURL + profilePath
	logoutURL   = baseURL + "/webruntime/logout"
	executeURL  = baseURL + "/webruntime/api/apex/execute"
	searchURL   = executeURL + "?asGuest=false&htmlEncode=false&language=en-US"
)
