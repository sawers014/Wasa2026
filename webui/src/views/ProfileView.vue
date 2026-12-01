<script>
import Avatar from '../components/Avatar.vue'
import {api, apiErrorMessage} from '../services/api.js'
import {getToken, getName, setName} from '../services/session.js'

export default {
	components: {Avatar},
	data() {
		return {
			self: {name: getName(), photoUrl: ''},
			name: getName(),
			saving: false,
			uploading: false,
			errormsg: null,
			success: null,
		}
	},
	mounted() {
		this.load()
	},
	methods: {
		async load() {
			try {
				const users = await api.searchUsers()
				const me = users.find((user) => user.identifier === getToken())
				if (me) {
					this.self = {name: me.name, photoUrl: me.photoUrl || ''}
					this.name = me.name
					setName(me.name)
				}
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
		},
		async rename() {
			const name = this.name.trim()
			this.saving = true
			this.errormsg = null
			this.success = null
			try {
				const user = await api.setMyName(name)
				setName(user.name)
				this.self.name = user.name
				this.success = 'Name updated.'
				window.dispatchEvent(new Event('profile-updated'))
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.saving = false
		},
		pickPhoto() {
			this.$refs.photoInput.click()
		},
		async onPhoto(event) {
			const file = event.target.files?.[0]
			event.target.value = ''
			if (!file) return
			this.uploading = true
			this.errormsg = null
			this.success = null
			try {
				const fileId = await api.uploadFile(file)
				await api.setMyPhoto(fileId)
				await this.load()
				this.success = 'Photo updated.'
				window.dispatchEvent(new Event('profile-updated'))
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.uploading = false
		},
	},
}
</script>

<template>
	<div class="p-3 p-md-4 profile-view">
		<h1 class="h4 mb-3">Profile</h1>

		<div class="card shadow-sm">
			<div class="card-body">
				<ErrorMsg v-if="errormsg" :msg="errormsg"></ErrorMsg>
				<div v-if="success" class="alert alert-success py-1 px-2 small">{{ success }}</div>

				<div class="d-flex align-items-center gap-3 mb-4">
					<Avatar :name="self.name" :photo-url="self.photoUrl" :size="72"/>
					<div>
						<div class="fw-semibold">{{ self.name }}</div>
						<input ref="photoInput" type="file" class="d-none" accept="image/*"
							@change="onPhoto">
						<button class="btn btn-sm btn-outline-secondary mt-1" type="button"
							:disabled="uploading" @click="pickPhoto">
							<span v-if="uploading" class="spinner-border spinner-border-sm me-1"></span>
							<i v-else class="bi bi-camera me-1"></i> Change photo
						</button>
					</div>
				</div>

				<form class="row g-2 align-items-end" @submit.prevent="rename">
					<div class="col-sm-6">
						<label for="profileName" class="form-label">Username</label>
						<input id="profileName" v-model="name" type="text" class="form-control"
							minlength="3" maxlength="16">
					</div>
					<div class="col-auto">
						<button type="submit" class="btn btn-primary"
							:disabled="saving || name.trim().length < 3">
							<span v-if="saving" class="spinner-border spinner-border-sm me-1"></span>
							Save
						</button>
					</div>
				</form>
			</div>
		</div>
	</div>
</template>

<style>
.profile-view {
	max-width: 640px;
}
</style>
