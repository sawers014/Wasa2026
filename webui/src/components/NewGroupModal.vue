<script>
import Avatar from './Avatar.vue'
import {api, apiErrorMessage} from '../services/api.js'
import {getToken} from '../services/session.js'

export default {
	components: {Avatar},
	emits: ['close', 'created'],
	data() {
		return {
			name: '',
			query: '',
			users: [],
			selected: [],
			loading: false,
			saving: false,
			errormsg: null,
			debounce: null,
		}
	},
	computed: {
		canCreate() {
			return !this.saving && this.name.trim().length > 0 && this.selected.length > 0
		},
	},
	mounted() {
		this.load()
		this.$nextTick(() => this.$refs.name?.focus())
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
		toggle(user) {
			const index = this.selected.indexOf(user.identifier)
			if (index === -1) {
				this.selected.push(user.identifier)
			} else {
				this.selected.splice(index, 1)
			}
		},
		async create() {
			if (!this.canCreate) return
			this.saving = true
			this.errormsg = null
			try {
				const group = await api.createGroup(this.name.trim(), this.selected)
				this.$emit('created', group)
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.saving = false
		},
	},
}
</script>

<template>
	<div class="app-modal-backdrop" @click.self="$emit('close')">
		<div class="app-modal card shadow">
			<div class="card-body">
				<div class="d-flex align-items-center justify-content-between mb-3">
					<h2 class="h5 mb-0">New group</h2>
					<button class="btn btn-sm btn-outline-secondary" type="button" @click="$emit('close')">
						<i class="bi bi-x-lg"></i>
					</button>
				</div>

				<label for="groupName" class="form-label">Group name</label>
				<input id="groupName" ref="name" v-model="name" type="text" class="form-control mb-3"
					maxlength="64" placeholder="Team">

				<label for="groupSearch" class="form-label">Members</label>
				<input id="groupSearch" v-model="query" type="search" class="form-control mb-3"
					placeholder="Search users..." maxlength="16" @input="search">

				<ErrorMsg v-if="errormsg" :msg="errormsg"></ErrorMsg>
				<LoadingSpinner :loading="loading">
					<p v-if="users.length === 0" class="text-body-secondary small mb-0">No users found.</p>
					<div class="list-group list-group-flush user-picker mb-3">
						<button v-for="user in users" :key="user.identifier" type="button"
							class="list-group-item list-group-item-action d-flex align-items-center gap-2"
							@click="toggle(user)">
							<input class="form-check-input mt-0" type="checkbox" tabindex="-1"
								:checked="selected.includes(user.identifier)">
							<Avatar :name="user.name" :photo-url="user.photoUrl" :size="34"/>
							<span class="fw-semibold">{{ user.name }}</span>
						</button>
					</div>
				</LoadingSpinner>

				<button class="btn btn-primary w-100" type="button" :disabled="!canCreate" @click="create">
					<span v-if="saving" class="spinner-border spinner-border-sm me-2"></span>
					Create group
				</button>
			</div>
		</div>
	</div>
</template>
