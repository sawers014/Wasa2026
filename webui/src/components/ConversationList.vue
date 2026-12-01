<script>
import {api, apiErrorMessage} from '../services/api.js'
import Avatar from './Avatar.vue'

export default {
	components: {Avatar},
	emits: ['new-chat', 'new-group'],
	data() {
		return {
			conversations: [],
			errormsg: null,
			timer: null,
		}
	},
	mounted() {
		this.load()
		this.timer = setInterval(() => {
			if (!document.hidden) this.load()
		}, 3000)
	},
	beforeUnmount() {
		clearInterval(this.timer)
	},
	methods: {
		async load() {
			try {
				this.conversations = await api.getConversations()
				this.errormsg = null
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
		},
		preview(conversation) {
			if (!conversation.lastMessageType) return 'No messages yet'
			if (conversation.lastMessageType === 'photo') return 'Photo'
			if (conversation.lastMessageType === 'file') return 'File'
			return conversation.lastMessagePreview || 'Message'
		},
		previewIcon(conversation) {
			if (conversation.lastMessageType === 'photo') return 'bi-image'
			if (conversation.lastMessageType === 'file') return 'bi-paperclip'
			return null
		},
		time(conversation) {
			if (!conversation.lastMessageAt) return ''
			const date = new Date(conversation.lastMessageAt)
			if (Number.isNaN(date.getTime())) return ''
			const today = new Date()
			const sameDay = date.toDateString() === today.toDateString()
			return new Intl.DateTimeFormat(undefined, sameDay
				? {hour: '2-digit', minute: '2-digit'}
				: {day: '2-digit', month: '2-digit'}).format(date)
		},
	},
}
</script>

<template>
	<div class="d-flex flex-column h-100">
		<div class="d-flex align-items-center justify-content-between px-3 py-2">
			<span class="sidebar-heading m-0 px-0">Chats</span>
			<div class="btn-group btn-group-sm">
				<button class="btn btn-outline-secondary" type="button" title="New chat"
					@click="$emit('new-chat')">
					<i class="bi bi-person-plus"></i>
				</button>
				<button class="btn btn-outline-secondary" type="button" title="New group"
					@click="$emit('new-group')">
					<i class="bi bi-people"></i>
				</button>
			</div>
		</div>

		<div v-if="errormsg" class="alert alert-warning py-1 px-2 mx-2 small mb-1">{{ errormsg }}</div>

		<div class="conversation-list flex-grow-1">
			<p v-if="conversations.length === 0" class="text-body-secondary small px-3 py-2">
				No conversations yet. Start one with the buttons above.
			</p>
			<RouterLink v-for="conversation in conversations" :key="conversation.id"
				:to="'/c/' + conversation.id" class="conversation-item" active-class="active"
				data-bs-dismiss="offcanvas" data-bs-target="#sidebarMenu">
				<Avatar :name="conversation.name" :photo-url="conversation.photoUrl" :size="42"/>
				<span class="conversation-text">
					<span class="conversation-line">
						<span class="conversation-name">{{ conversation.name }}</span>
						<span class="conversation-time">{{ time(conversation) }}</span>
					</span>
					<span class="conversation-preview">
						<i v-if="previewIcon(conversation)" :class="'bi ' + previewIcon(conversation)"
							class="me-1"></i>
						{{ preview(conversation) }}
					</span>
				</span>
			</RouterLink>
		</div>
	</div>
</template>

<style>
.conversation-list {
	overflow-y: auto;
}

.conversation-item {
	display: flex;
	align-items: center;
	gap: 0.65rem;
	padding: 0.6rem 0.9rem;
	color: var(--bs-body-color);
	text-decoration: none;
	border-left: 3px solid transparent;
}

.conversation-item:hover {
	background: var(--bs-secondary-bg);
	color: var(--bs-body-color);
}

.conversation-item.active {
	background: var(--fc-accent-soft);
	border-left-color: var(--fc-accent);
}

.conversation-text {
	min-width: 0;
	flex-grow: 1;
}

.conversation-line {
	display: flex;
	align-items: baseline;
	justify-content: space-between;
	gap: 0.5rem;
}

.conversation-name {
	font-weight: 600;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.conversation-time {
	font-size: 0.72rem;
	color: var(--bs-secondary-color);
	flex-shrink: 0;
}

.conversation-preview {
	display: block;
	font-size: 0.8rem;
	color: var(--bs-secondary-color);
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
</style>
