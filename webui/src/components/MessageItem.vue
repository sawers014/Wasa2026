<script>
export default {
	props: {
		message: {type: Object, required: true},
		own: {type: Boolean, default: false},
		showSender: {type: Boolean, default: false},
	},
	computed: {
		file() {
			return this.message.file || null
		},
		isPhoto() {
			return this.message.type === 'photo' && this.file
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
	},
}
</script>

<template>
	<div class="message-row" :class="own ? 'own' : 'other'">
		<div class="message-bubble" :class="own ? 'bubble-own' : 'bubble-other'">
			<div v-if="showSender" class="message-sender">{{ message.sender.name }}</div>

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
				<a v-if="file?.downloadUrl" :href="file.downloadUrl" target="_blank" rel="noopener"
					class="btn btn-sm btn-outline-secondary" title="Download">
					<i class="bi bi-download"></i>
				</a>
				<span v-else class="small text-body-secondary">Unavailable</span>
				<p v-if="message.content" class="mb-0 mt-2 message-text w-100">{{ message.content }}</p>
			</div>

			<div class="message-meta">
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

.message-meta {
	display: flex;
	align-items: center;
	justify-content: flex-end;
	gap: 0.25rem;
	margin-top: 0.15rem;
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
