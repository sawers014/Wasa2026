<script>
import {api, apiErrorMessage} from '../services/api.js'

export default {
	props: {
		conversationId: {type: String, required: true},
		replyTo: {type: Object, default: null},
	},
	emits: ['sent', 'cancel-reply'],
	data() {
		return {
			text: '',
			file: null,
			busy: false,
			errormsg: null,
		}
	},
	computed: {
		canSend() {
			return !this.busy && (this.text.trim() !== '' || this.file !== null)
		},
		fileSize() {
			const size = this.file?.size || 0
			if (size < 1024) return `${size} B`
			if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
			return `${(size / (1024 * 1024)).toFixed(1)} MB`
		},
		replyPreview() {
			if (!this.replyTo) return ''
			if (this.replyTo.type === 'photo') return 'Photo'
			if (this.replyTo.type === 'file') return this.replyTo.file?.fileName || 'File'
			return this.replyTo.content || 'Message'
		},
	},
	methods: {
		pickFile() {
			this.$refs.fileInput.click()
		},
		onFile(event) {
			this.file = event.target.files?.[0] || null
			this.errormsg = null
		},
		removeFile() {
			this.file = null
			this.$refs.fileInput.value = ''
		},
		async send() {
			if (!this.canSend) return
			this.busy = true
			this.errormsg = null
			try {
				const replyToMessageId = this.replyTo?.id || ''
				if (this.file) {
					const file = this.file
					const type = file.type.startsWith('image/') ? 'photo' : 'file'
					const fileId = await api.uploadFile(file)
					await api.sendMessage(this.conversationId, {
						type,
						content: this.text.trim(),
						fileId,
						replyToMessageId,
					})
				} else {
					await api.sendMessage(this.conversationId, {
						type: 'text',
						content: this.text.trim(),
						fileId: '',
						replyToMessageId,
					})
				}
				this.text = ''
				this.removeFile()
				this.$emit('sent')
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.busy = false
		},
	},
}
</script>

<template>
	<div class="composer border-top">
		<div v-if="errormsg" class="alert alert-warning py-1 px-2 small mb-2">{{ errormsg }}</div>

		<div v-if="replyTo" class="composer-file composer-reply">
			<i class="bi bi-reply"></i>
			<span class="composer-file-name">{{ replyTo.sender?.name }}</span>
			<span class="text-body-secondary small text-truncate">{{ replyPreview }}</span>
			<button class="btn btn-sm btn-link text-danger p-0 ms-auto" type="button"
				title="Cancel reply" @click="$emit('cancel-reply')">
				<i class="bi bi-x-lg"></i>
			</button>
		</div>

		<div v-if="file" class="composer-file">
			<i class="bi bi-paperclip"></i>
			<span class="composer-file-name">{{ file.name }}</span>
			<span class="text-body-secondary small">{{ fileSize }}</span>
			<button class="btn btn-sm btn-link text-danger p-0 ms-auto" type="button" title="Remove"
				@click="removeFile">
				<i class="bi bi-x-lg"></i>
			</button>
		</div>

		<div class="composer-row">
			<input ref="fileInput" type="file" class="d-none" @change="onFile">
			<button class="btn btn-outline-secondary" type="button" title="Attach a photo or file"
				:disabled="busy" @click="pickFile">
				<i class="bi bi-paperclip"></i>
			</button>
			<textarea v-model="text" class="form-control" rows="1" maxlength="4096"
				:placeholder="file ? 'Add a caption...' : 'Write a message...'"
				@keydown.enter.exact.prevent="send"></textarea>
			<button class="btn btn-primary" type="button" :disabled="!canSend" @click="send"
				title="Send">
				<span v-if="busy" class="spinner-border spinner-border-sm"></span>
				<i v-else class="bi bi-send"></i>
			</button>
		</div>
	</div>
</template>

<style>
.composer {
	padding: 0.75rem 1rem;
	flex-shrink: 0;
	background: var(--bs-body-bg);
}

.composer-row {
	display: flex;
	align-items: flex-end;
	gap: 0.5rem;
}

.composer-row textarea {
	resize: none;
	max-height: 8rem;
	overflow-y: auto;
}

.composer-file {
	display: flex;
	align-items: center;
	gap: 0.5rem;
	margin-bottom: 0.5rem;
	padding: 0.35rem 0.5rem;
	border-radius: 0.5rem;
	background: var(--bs-secondary-bg);
	font-size: 0.85rem;
}

.composer-file-name {
	font-weight: 600;
	overflow-wrap: anywhere;
}
</style>
