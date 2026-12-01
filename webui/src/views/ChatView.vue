<script>
import Avatar from '../components/Avatar.vue'
import MessageItem from '../components/MessageItem.vue'
import MessageComposer from '../components/MessageComposer.vue'
import GroupSettingsModal from '../components/GroupSettingsModal.vue'
import {api, apiErrorMessage} from '../services/api.js'
import {getToken} from '../services/session.js'

export default {
	components: {Avatar, MessageItem, MessageComposer, GroupSettingsModal},
	data() {
		return {
			conversation: null,
			loading: false,
			errormsg: null,
			notFound: false,
			timer: null,
			lastCount: -1,
			groupSettingsOpen: false,
		}
	},
	computed: {
		conversationId() {
			return this.$route.params.id || ''
		},
		messages() {
			return [...(this.conversation?.messages || [])].reverse()
		},
		memberCount() {
			return this.conversation?.members?.length || 0
		},
	},
	watch: {
		conversationId() {
			this.start()
		},
	},
	mounted() {
		this.start()
	},
	beforeUnmount() {
		this.stop()
	},
	methods: {
		start() {
			this.stop()
			this.conversation = null
			this.errormsg = null
			this.notFound = false
			this.lastCount = -1
			if (!this.conversationId) return
			this.load()
			this.timer = setInterval(() => {
				if (!document.hidden) this.load()
			}, 2000)
		},
		stop() {
			clearInterval(this.timer)
			this.timer = null
		},
		async load() {
			if (!this.conversationId) return
			this.loading = !this.conversation
			try {
				this.conversation = await api.getConversation(this.conversationId)
				this.errormsg = null
				this.notFound = false
				const count = this.conversation.messages?.length || 0
				if (count !== this.lastCount) {
					this.lastCount = count
					await this.scrollToBottom()
				}
			} catch (e) {
				if (e.response?.status === 404) {
					this.notFound = true
					this.stop()
				} else {
					this.errormsg = apiErrorMessage(e)
				}
			}
			this.loading = false
		},
		async scrollToBottom() {
			await this.$nextTick()
			const scroller = this.$refs.scroller
			if (scroller) scroller.scrollTop = scroller.scrollHeight
		},
		isOwn(message) {
			return message.sender.identifier === getToken()
		},
		onLeft() {
			this.groupSettingsOpen = false
			this.stop()
			this.$router.push('/')
		},
	},
}
</script>

<template>
	<div v-if="!conversationId" class="chat-empty d-flex align-items-center justify-content-center h-100">
		<div class="text-center text-body-secondary">
			<i class="bi bi-chat-square-dots display-4 d-block mb-2"></i>
			<p class="mb-0">Select a conversation, or start a new one.</p>
		</div>
	</div>

	<div v-else class="chat-view">
		<header v-if="conversation" class="chat-header border-bottom">
			<Avatar :name="conversation.name" :photo-url="conversation.photoUrl" :size="36"/>
			<div class="chat-header-text">
				<div class="fw-semibold">{{ conversation.name }}</div>
				<div class="small text-body-secondary">
					<span v-if="conversation.type === 'group'">{{ memberCount }} members</span>
					<span v-else>Direct message</span>
				</div>
			</div>
			<button v-if="conversation.type === 'group'" class="btn btn-sm btn-outline-secondary"
				type="button" title="Group settings" @click="groupSettingsOpen = true">
				<i class="bi bi-gear"></i>
			</button>
		</header>

		<div v-if="errormsg" class="alert alert-warning m-2 py-1 px-2 small">{{ errormsg }}</div>

		<div v-if="notFound" class="p-4">
			<ErrorMsg msg="Conversation not found."></ErrorMsg>
			<RouterLink to="/" class="btn btn-outline-secondary btn-sm">Back to chats</RouterLink>
		</div>

		<LoadingSpinner v-else-if="loading && !conversation" :loading="true"></LoadingSpinner>

		<div v-else ref="scroller" class="message-list flex-grow-1">
			<p v-if="messages.length === 0" class="text-center text-body-secondary small py-4 mb-0">
				No messages yet. Say hello!
			</p>
			<MessageItem v-for="message in messages" :key="message.id" :message="message"
				:own="isOwn(message)"
				:show-sender="conversation.type === 'group' && !isOwn(message)"/>
		</div>

		<MessageComposer v-if="conversation" :conversation-id="conversationId" @sent="load"/>

		<GroupSettingsModal v-if="groupSettingsOpen && conversation" :conversation="conversation"
			@close="groupSettingsOpen = false" @done="load" @left="onLeft"/>
	</div>
</template>

<style>
.chat-view {
	display: flex;
	flex-direction: column;
	height: 100%;
	min-height: 0;
}

.chat-header {
	display: flex;
	align-items: center;
	gap: 0.65rem;
	padding: 0.65rem 1rem;
	flex-shrink: 0;
}

.chat-header-text {
	min-width: 0;
	flex-grow: 1;
}

.message-list {
	overflow-y: auto;
	padding: 1rem;
	min-height: 0;
}

.chat-empty {
	color: var(--bs-secondary-color);
}
</style>
