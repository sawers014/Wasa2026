<script>
import Avatar from './Avatar.vue'
import {api, apiErrorMessage} from '../services/api.js'

export default {
	components: {Avatar},
	props: {
		conversation: {type: Object, required: true},
	},
	emits: ['close', 'done', 'left'],
	data() {
		return {
			name: this.conversation.name,
			query: '',
			users: [],
			loading: false,
			busy: false,
			errormsg: null,
			debounce: null,
		}
	},
	computed: {
		memberIDs() {
			return new Set((this.conversation.members || []).map((member) => member.identifier))
		},
		availableUsers() {
			return this.users.filter((user) => !this.memberIDs.has(user.identifier))
		},
	},
	mounted() {
		this.loadUsers()
	},
	beforeUnmount() {
		clearTimeout(this.debounce)
	},
	methods: {
		async loadUsers() {
			this.loading = true
			try {
				this.users = await api.searchUsers(this.query.trim())
				this.errormsg = null
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.loading = false
		},
		search() {
			clearTimeout(this.debounce)
			this.debounce = setTimeout(() => this.loadUsers(), 250)
		},
		async rename() {
			const name = this.name.trim()
			if (!name || name === this.conversation.name) return
			this.busy = true
			this.errormsg = null
			try {
				await api.setGroupName(this.conversation.id, name)
				this.$emit('done')
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.busy = false
		},
		pickPhoto() {
			this.$refs.photoInput.click()
		},
		async onPhoto(event) {
			const file = event.target.files?.[0]
			event.target.value = ''
			if (!file) return
			this.busy = true
			this.errormsg = null
			try {
				const fileId = await api.uploadFile(file)
				await api.setGroupPhoto(this.conversation.id, fileId)
				this.$emit('done')
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.busy = false
		},
		async add(user) {
			this.busy = true
			this.errormsg = null
			try {
				await api.addToGroup(this.conversation.id, user.identifier)
				this.$emit('done')
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.busy = false
		},
		async leave() {
			if (!window.confirm('Leave this group?')) return
			this.busy = true
			this.errormsg = null
			try {
				await api.leaveGroup(this.conversation.id)
				this.$emit('left')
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
					<h2 class="h5 mb-0">Group settings</h2>
					<button class="btn btn-sm btn-outline-secondary" type="button" @click="$emit('close')">
						<i class="bi bi-x-lg"></i>
					</button>
				</div>

				<ErrorMsg v-if="errormsg" :msg="errormsg"></ErrorMsg>

				<div class="d-flex align-items-center gap-3 mb-3">
					<Avatar :name="conversation.name" :photo-url="conversation.photoUrl" :size="56"/>
					<div>
						<input ref="photoInput" type="file" class="d-none" accept="image/*"
							@change="onPhoto">
						<button class="btn btn-sm btn-outline-secondary" type="button" :disabled="busy"
							@click="pickPhoto">
							<i class="bi bi-camera me-1"></i> Change photo
						</button>
					</div>
				</div>

				<label for="settingsName" class="form-label">Name</label>
				<div class="input-group mb-3">
					<input id="settingsName" v-model="name" type="text" class="form-control"
						maxlength="64">
					<button class="btn btn-outline-secondary" type="button" :disabled="busy"
						@click="rename">Rename</button>
				</div>

				<label for="addSearch" class="form-label">Add a member</label>
				<input id="addSearch" v-model="query" type="search" class="form-control mb-2"
					placeholder="Search users..." maxlength="16" @input="search">
				<LoadingSpinner :loading="loading">
					<p v-if="availableUsers.length === 0" class="text-body-secondary small">No users to add.</p>
					<div class="list-group list-group-flush user-picker mb-3">
						<button v-for="user in availableUsers" :key="user.identifier" type="button"
							class="list-group-item list-group-item-action d-flex align-items-center gap-2"
							:disabled="busy" @click="add(user)">
							<Avatar :name="user.name" :photo-url="user.photoUrl" :size="32"/>
							<span class="fw-semibold">{{ user.name }}</span>
							<i class="bi bi-plus-lg ms-auto"></i>
						</button>
					</div>
				</LoadingSpinner>

				<button class="btn btn-outline-danger w-100" type="button" :disabled="busy" @click="leave">
					<i class="bi bi-box-arrow-left me-1"></i> Leave group
				</button>
			</div>
		</div>
	</div>
</template>
