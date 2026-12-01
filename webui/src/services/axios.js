import axios from "axios";
import {getToken, clearSession} from './session.js'

const instance = axios.create({
	baseURL: __API_URL__,
	timeout: 1000 * 5
});

instance.interceptors.request.use((config) => {
	const token = getToken()
	if (token) {
		config.headers.Authorization = `Bearer ${token}`
	}
	return config
})

instance.interceptors.response.use(
	(response) => response,
	(error) => {
		if (error.response?.status === 401) {
			clearSession()
			window.dispatchEvent(new Event('session-expired'))
		}
		return Promise.reject(error)
	}
)

export default instance;
