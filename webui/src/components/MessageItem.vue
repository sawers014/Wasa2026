<script>
import {api, apiErrorMessage} from '../services/api.js'
import {getToken} from '../services/session.js'

const EMOJIS = ['👍', '❤️', '😂', '😮', '😢', '🙏']

export default {
	props: {
		message: {type: Object, required: true},
		own: {type: Boolean, default: false},
		showSender: {type: Boolean, default: false},
		// The message this one replies to, when it is still visible.
		replyTo: {type: Object, default: null},
	},
	emits: ['reply', 'forward', 'react', 'unreact', 'delete'],
	data() {
		return {
			emojis: EMOJIS,
			showReactions: false,
			errormsg: null,
		}
	},
	computed: {
		file() {
			return this.message.file || null
		},
		isPhoto() {
			return this.message.type === 'photo' && this.file
		},
		reactions() {
			return this.message.reactions || []
		},
		time() {
			const date = new Date(this.message.timestamp)
			if (Number.isNaN(date.getTime())) return ''
			const today = new Date()
			const sameDay = date.toDateString() === today.toDateString()
			return new Intl.DateTimeFormat(undefined, sameDay
				? {hour: '2-digit', minute: '2-digit'}
				: {day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit'}).format(date)
		},
		fileIcon() {
			const type = this.file?.contentType || ''
			if (type.startsWith('image/')) return 'bi-file-earmark-image'
			if (type === 'application/pdf') return 'bi-file-earmark-pdf'
			if (type.startsWith('audio/')) return 'bi-file-earmark-music'
			if (type.startsWith('video/')) return 'bi-file-earmark-play'
			if (type.includes('zip') || type.includes('compressed')) return 'bi-file-earmark-zip'
			return 'bi-file-earmark'
		},
		fileSize() {
			const size = this.file?.size || 0
			if (size < 1024) return `${size} B`
			if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
			return `${(size / (1024 * 1024)).toFixed(1)} MB`
		},
		status() {
			return ['delivered', 'read'].includes(this.message.status) ? this.message.status : 'sent'
		},
		statusLabel() {
			return {sent: 'Sent', delivered: 'Delivered', read: 'Read'}[this.status]
		},
		statusIcon() {
			return this.status === 'sent' ? 'bi-check2' : 'bi-check2-all'
		},
		replyPreview() {
			if (!this.replyTo) return 'Message unavailable'
			if (this.replyTo.type === 'photo') return 'Photo'
			if (this.replyTo.type === 'file') return this.replyTo.file?.fileName || 'File'
			return this.replyTo.content || 'Message'
		},
	},
	methods: {
		snippet(message) {
			if (message.type === 'photo') return 'Photo'
			if (message.type === 'file') return message.file?.fileName || 'File'
			return message.content || 'Message'
		},
		react(emoji) {
			this.showReactions = false
			this.$emit('react', {message: this.message, emoji})
		},
		isOwnReaction(reaction) {
			return reaction.user?.identifier === getToken()
		},
		onReaction(reaction) {
			if (this.isOwnReaction(reaction)) {
				this.$emit('unreact', {message: this.message, reactionId: reaction.id})
			}
		},
		// getFile returns a fresh presigned URL; the one in the message may have expired.
		async download() {
			this.errormsg = null
			try {
				const {downloadUrl} = await api.getFile(this.file.fileId)
				window.open(downloadUrl, '_blank', 'noopener')
			} catch (e) {
				if (this.file.downloadUrl) {
					window.open(this.file.downloadUrl, '_blank', 'noopener')
				} else {
					this.errormsg = apiErrorMessage(e)
				}
			}
		},
	},
}
</script>

<template>
	<div class="message-row" :class="own ? 'own' : 'other'">
		<div class="message-bubble" :class="own ? 'bubble-own' : 'bubble-other'">
			<div v-if="showSender" class="message-sender">{{ message.sender.name }}</div>

			<div v-if="message.forwardedFromMessageId" class="message-forwarded">
				<i class="bi bi-share me-1"></i> Forwarded
			</div>

			<div v-if="message.replyToMessageId" class="message-quote">
				<span class="message-quote-author">{{ replyTo?.sender?.name || 'Unknown' }}</span>
				<span class="message-quote-text">{{ replyPreview }}</span>
			</div>

			<p v-if="message.type === 'text'" class="mb-1 message-text">{{ message.content }}</p>

			<div v-else-if="isPhoto" class="message-photo">
				<a v-if="file.downloadUrl" :href="file.downloadUrl" target="_blank" rel="noopener">
					<img :src="file.downloadUrl" :alt="file.fileName">
				</a>
				<div v-else class="text-body-secondary small">[photo unavailable]</div>
				<p v-if="message.content" class="mb-0 mt-1 message-text">{{ message.content }}</p>
			</div>

			<div v-else-if="message.type === 'file'" class="message-file">
				<i :class="'bi ' + fileIcon"></i>
				<div class="message-file-text">
					<div class="message-file-name">{{ file?.fileName || 'File' }}</div>
					<div class="message-file-size">{{ fileSize }}</div>
				</div>
				<button v-if="file" class="btn btn-sm btn-outline-secondary" type="button"
					title="Download" @click="download">
					<i class="bi bi-download"></i>
				</button>
				<span v-else class="small text-body-secondary">Unavailable</span>
				<p v-if="message.content" class="mb-0 mt-2 message-text w-100">{{ message.content }}</p>
			</div>

			<div v-if="errormsg" class="small text-danger mt-1">{{ errormsg }}</div>

			<div v-if="reactions.length" class="message-reactions">
				<button v-for="reaction in reactions" :key="reaction.id" type="button"
					class="reaction-chip"
					:class="{mine: isOwnReaction(reaction)}"
					:title="reaction.user?.name || ''"
					@click="onReaction(reaction)">
					{{ reaction.emoji }} {{ reaction.user?.name }}
				</button>
			</div>

			<div v-if="showReactions" class="reaction-picker">
				<button v-for="emoji in emojis" :key="emoji" type="button" class="reaction-choice"
					:title="'React with ' + emoji" @click="react(emoji)">{{ emoji }}</button>
			</div>

			<div class="message-meta">
				<button class="message-action" type="button" title="React"
					@click="showReactions = !showReactions">
					<i class="bi bi-emoji-smile"></i>
				</button>
				<button class="message-action" type="button" title="Reply"
					@click="$emit('reply', message)">
					<i class="bi bi-reply"></i>
				</button>
				<button class="message-action" type="button" title="Forward"
					@click="$emit('forward', message)">
					<i class="bi bi-share"></i>
				</button>
				<button v-if="own" class="message-action" type="button" title="Delete"
					@click="$emit('delete', message)">
					<i class="bi bi-trash"></i>
				</button>
				<span class="message-time">{{ time }}</span>
				<span v-if="own" class="message-status" :class="'status-' + status"
					:title="statusLabel" :aria-label="statusLabel">
					<i :class="'bi ' + statusIcon" aria-hidden="true"></i>
				</span>
			</div>
		</div>
	</div>
</template>

<style>
.message-row {
	display: flex;
	margin-bottom: 0.5rem;
}

.message-row.own {
	justify-content: flex-end;
}

.message-bubble {
	max-width: min(75%, 640px);
	padding: 0.5rem 0.7rem;
	border-radius: 0.9rem;
}

.bubble-own {
	background: var(--fc-accent-soft);
	border-bottom-right-radius: 0.25rem;
}

.bubble-other {
	background: var(--bs-secondary-bg);
	border-bottom-left-radius: 0.25rem;
}

.message-sender {
	font-size: 0.78rem;
	font-weight: 600;
	color: var(--fc-accent);
	margin-bottom: 0.15rem;
}

.message-forwarded {
	font-size: 0.75rem;
	font-style: italic;
	color: var(--bs-secondary-color);
	margin-bottom: 0.15rem;
}

.message-quote {
	display: flex;
	flex-direction: column;
	border-left: 3px solid var(--fc-accent);
	padding: 0.1rem 0.5rem;
	margin-bottom: 0.3rem;
	font-size: 0.78rem;
	background: rgba(var(--fc-accent-rgb), 0.08);
	border-radius: 0.25rem;
}

.message-quote-author {
	font-weight: 600;
	color: var(--fc-accent);
}

.message-quote-text {
	color: var(--bs-secondary-color);
	overflow-wrap: anywhere;
}

.message-text {
	white-space: pre-wrap;
	overflow-wrap: anywhere;
}

.message-photo img {
	display: block;
	max-width: 320px;
	max-height: 320px;
	border-radius: 0.5rem;
	object-fit: cover;
}

.message-file {
	display: flex;
	align-items: center;
	flex-wrap: wrap;
	gap: 0.6rem;
}

.message-file > .bi {
	font-size: 1.6rem;
	color: var(--fc-accent);
}

.message-file-text {
	min-width: 0;
	flex-grow: 1;
}

.message-file-name {
	font-weight: 600;
	overflow-wrap: anywhere;
}

.message-file-size {
	font-size: 0.75rem;
	color: var(--bs-secondary-color);
}

.message-reactions {
	display: flex;
	flex-wrap: wrap;
	gap: 0.25rem;
	margin-top: 0.3rem;
}

.reaction-chip {
	border: 1px solid var(--bs-border-color);
	background: var(--bs-body-bg);
	border-radius: 1rem;
	padding: 0 0.4rem;
	font-size: 0.75rem;
	line-height: 1.4;
}

.reaction-chip.mine {
	border-color: var(--fc-accent);
	color: var(--fc-accent);
}

.reaction-picker {
	display: flex;
	gap: 0.15rem;
	margin-top: 0.3rem;
}

.reaction-choice {
	border: none;
	background: transparent;
	font-size: 1.1rem;
	line-height: 1;
	padding: 0.1rem;
}

.message-meta {
	display: flex;
	align-items: center;
	justify-content: flex-end;
	gap: 0.3rem;
	margin-top: 0.15rem;
}

.message-action {
	border: none;
	background: transparent;
	color: var(--bs-secondary-color);
	font-size: 0.85rem;
	line-height: 1;
	padding: 0 0.1rem;
	opacity: 0.7;
}

.message-action:hover {
	color: var(--fc-accent);
	opacity: 1;
}

.message-time {
	font-size: 0.7rem;
	color: var(--bs-secondary-color);
}

.message-status {
	display: inline-flex;
	font-size: 0.85rem;
	line-height: 1;
	color: var(--bs-secondary-color);
}

.message-status.status-read {
	color: var(--fc-accent);
}
</style>
