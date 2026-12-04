<script>
import Avatar from './Avatar.vue'
import {api, apiErrorMessage} from '../services/api.js'

export default {
	components: {Avatar},
	props: {
		message: {type: Object, required: true},
		currentConversationId: {type: String, default: ''},
	},
	emits: ['close', 'forwarded'],
	data() {
		return {
			conversations: [],
			loading: false,
			busy: false,
			errormsg: null,
		}
	},
	computed: {
		targets() {
			return this.conversations.filter((c) => c.id !== this.currentConversationId)
		},
		preview() {
			if (this.message.type === 'photo') return 'Photo'
			if (this.message.type === 'file') return this.message.file?.fileName || 'File'
			return this.message.content || 'Message'
		},
	},
	mounted() {
		this.load()
	},
	methods: {
		async load() {
			this.loading = true
			try {
				this.conversations = await api.getConversations()
				this.errormsg = null
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.loading = false
		},
		async choose(conversation) {
			this.busy = true
			this.errormsg = null
			try {
				await api.forwardMessage(this.message.id, conversation.id)
				this.$emit('forwarded')
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.busy = false
		},
	},
}
</script>

<template>
	<div class="app-modal-backdrop" @click.self="$emit('close')">
		<div class="app-modal card shadow">
			<div class="card-body">
				<div class="d-flex align-items-center justify-content-between mb-3">
					<h2 class="h5 mb-0">Forward message</h2>
					<button class="btn btn-sm btn-outline-secondary" type="button" @click="$emit('close')">
						<i class="bi bi-x-lg"></i>
					</button>
				</div>

				<div class="message-quote mb-3">
					<span class="message-quote-author">{{ message.sender.name }}</span>
					<span class="message-quote-text">{{ preview }}</span>
				</div>

				<ErrorMsg v-if="errormsg" :msg="errormsg"></ErrorMsg>
				<LoadingSpinner :loading="loading">
					<p v-if="targets.length === 0" class="text-body-secondary small mb-0">
						No other conversation to forward to.
					</p>
					<div class="list-group list-group-flush user-picker">
						<button v-for="conversation in targets" :key="conversation.id" type="button"
							class="list-group-item list-group-item-action d-flex align-items-center gap-2"
							:disabled="busy" @click="choose(conversation)">
							<Avatar :name="conversation.name" :photo-url="conversation.photoUrl" :size="34"/>
							<span class="fw-semibold">{{ conversation.name }}</span>
							<i class="bi bi-send ms-auto"></i>
						</button>
					</div>
				</LoadingSpinner>
			</div>
		</div>
	</div>
</template>
