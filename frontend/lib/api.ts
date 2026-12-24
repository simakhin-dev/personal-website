import axios from 'axios'

export const $api = axios.create({
	baseURL: process.env.FRONTEND_URL,
	headers: {
		"Content-Type": "application/json"
	}
})