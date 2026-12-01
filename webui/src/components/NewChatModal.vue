<script>
import Avatar from './Avatar.vue'
import {api, apiErrorMessage} from '../services/api.js'
import {getToken} from '../services/session.js'

export default {
	components: {Avatar},
	emits: ['close', 'created'],
	data() {
		return {
			query: '',
			users: [],
			loading: false,
			errormsg: null,
			debounce: null,
		}
	},
	mounted() {
		this.load()
		this.$nextTick(() => this.$refs.search?.focus())
	},
	beforeUnmount() {
		clearTimeout(this.debounce)
	},
	methods: {
		async load() {
			this.loading = true
			try {
				const users = await api.searchUsers(this.query.trim())
				this.users = users.filter((user) => user.identifier !== getToken())
				this.errormsg = null
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.loading = false
		},
		search() {
			clearTimeout(this.debounce)
			this.debounce = setTimeout(() => this.load(), 250)
		},
		async choose(user) {
			this.errormsg = null
			try {
				const conversation = await api.createConversation(user.identifier)
				this.$emit('created', conversation)
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
		},
	},
}
</script>

<template>
	<div class="app-modal-backdrop" @click.self="$emit('close')">
		<div class="app-modal card shadow">
			<div class="card-body">
				<div class="d-flex align-items-center justify-content-between mb-3">
					<h2 class="h5 mb-0">New chat</h2>
					<button class="btn btn-sm btn-outline-secondary" type="button" @click="$emit('close')">
						<i class="bi bi-x-lg"></i>
					</button>
				</div>

				<input ref="search" v-model="query" type="search" class="form-control mb-3"
					placeholder="Search users..." maxlength="16" @input="search">

				<ErrorMsg v-if="errormsg" :msg="errormsg"></ErrorMsg>
				<LoadingSpinner :loading="loading">
					<p v-if="users.length === 0" class="text-body-secondary small mb-0">No users found.</p>
					<div class="list-group list-group-flush user-picker">
						<button v-for="user in users" :key="user.identifier" type="button"
							class="list-group-item list-group-item-action d-flex align-items-center gap-2"
							@click="choose(user)">
							<Avatar :name="user.name" :photo-url="user.photoUrl" :size="34"/>
							<span class="fw-semibold">{{ user.name }}</span>
						</button>
					</div>
				</LoadingSpinner>
			</div>
		</div>
	</div>
</template>
