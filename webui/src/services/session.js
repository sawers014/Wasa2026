const TOKEN_KEY = 'wasatext.token'
const NAME_KEY = 'wasatext.name'

export function getToken() {
	return localStorage.getItem(TOKEN_KEY) || ''
}

export function getName() {
	return localStorage.getItem(NAME_KEY) || ''
}

export function setSession(identifier, name) {
	localStorage.setItem(TOKEN_KEY, identifier)
	localStorage.setItem(NAME_KEY, name)
}

export function setName(name) {
	localStorage.setItem(NAME_KEY, name)
}

export function clearSession() {
	localStorage.removeItem(TOKEN_KEY)
	localStorage.removeItem(NAME_KEY)
}
