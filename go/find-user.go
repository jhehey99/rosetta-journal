package main

var users = map[int]string{
	1: "ana",
	2: "ben",
	3: "chen",
}

// FindUser returns the user name for id, and false when there is no user.
func FindUser(id int) (string, bool) {
	user, ok := users[id]
	return user, ok
}

// DisplayName returns the user name for id, or "guest" when there is no user.
func DisplayName(id int) string {
	user, ok := FindUser(id)

	if !ok {
		return "guest"
	}

	return user
}
