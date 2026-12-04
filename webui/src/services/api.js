import axios from 'axios'
import client from './axios.js'

// api groups every call the UI makes; views never build endpoint paths.
export const api = {
	async login(name) {
		const {data} = await client.post('/session', {name})
		return data
	},

	async searchUsers(username = '') {
		const params = username ? {username} : {}
		const {data} = await client.get('/users', {params})
		return data
	},

	async setMyName(name) {
		const {data} = await client.put('/users/me/name', {name})
		return data
	},

	async setMyPhoto(fileId) {
		await client.put('/users/me/photo', {fileId})
	},

	async getConversations() {
		const {data} = await client.get('/conversations')
		return data
	},

	async createConversation(otherUserIdentifier) {
		const {data} = await client.post('/conversations', {otherUserIdentifier})
		return data
	},

	async getConversation(id) {
		const {data} = await client.get(`/conversations/${encodeURIComponent(id)}`)
		return data
	},

	async sendMessage(conversationId, {type, content = '', fileId = '', replyToMessageId = ''}) {
		const {data} = await client.post(`/conversations/${encodeURIComponent(conversationId)}/messages`, {
			type, content, fileId, replyToMessageId,
		})
		return data
	},

	async forwardMessage(messageId, targetConversationId) {
		const {data} = await client.post(`/messages/${encodeURIComponent(messageId)}/forward`, {
			targetConversationId,
		})
		return data
	},

	async commentMessage(messageId, emoji) {
		const {data} = await client.post(`/messages/${encodeURIComponent(messageId)}/comments`, {emoji})
		return data
	},

	async uncommentMessage(messageId, commentId) {
		await client.delete(
			`/messages/${encodeURIComponent(messageId)}/comments/${encodeURIComponent(commentId)}`)
	},

	async deleteMessage(messageId) {
		await client.delete(`/messages/${encodeURIComponent(messageId)}`)
	},

	async getFile(fileId) {
		const {data} = await client.get(`/files/${encodeURIComponent(fileId)}`)
		return data
	},

	async createGroup(name, memberIdentifiers) {
		const {data} = await client.post('/groups', {name, memberIdentifiers})
		return data
	},

	async setGroupName(id, name) {
		await client.put(`/groups/${encodeURIComponent(id)}/name`, {name})
	},

	async setGroupPhoto(id, fileId) {
		await client.put(`/groups/${encodeURIComponent(id)}/photo`, {fileId})
	},

	async addToGroup(id, identifier) {
		await client.post(`/groups/${encodeURIComponent(id)}/members`, {identifier})
	},

	async leaveGroup(id) {
		await client.delete(`/groups/${encodeURIComponent(id)}/members/me`)
	},

	// uploadFile performs the two-step presigned flow and returns the file ID.
	async uploadFile(file) {
		const contentType = file.type || 'application/octet-stream'
		const {data} = await client.post('/uploads', {
			fileName: file.name,
			contentType,
			size: file.size,
		})
		// S3 signs Content-Type and Content-Length: send the exact same values.
		await axios.put(data.uploadUrl, file, {headers: {'Content-Type': contentType}})
		return data.fileId
	},
}

export function apiErrorMessage(error) {
	if (error?.response?.data?.error) {
		return error.response.data.error
	}
	if (error?.response?.status) {
		return `Request failed (HTTP ${error.response.status})`
	}
	return error?.message || String(error)
}
