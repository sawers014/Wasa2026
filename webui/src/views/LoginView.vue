<script>
import {api, apiErrorMessage} from '../services/api.js'
import {setSession} from '../services/session.js'

export default {
	data() {
		return {
			name: '',
			saving: false,
			errormsg: null,
		}
	},
	computed: {
		canSubmit() {
			return !this.saving && this.name.trim().length >= 3
		},
	},
	methods: {
		async login() {
			const name = this.name.trim()
			this.saving = true
			this.errormsg = null
			try {
				const data = await api.login(name)
				setSession(data.identifier, name)
				// Recover the profile photo now; failure is not fatal.
				try {
					await api.searchUsers()
				} catch {
					// The shell retries on mount.
				}
				await this.$router.push('/')
			} catch (e) {
				this.errormsg = apiErrorMessage(e)
			}
			this.saving = false
		},
	},
}
</script>

<template>
	<div class="login-page d-flex align-items-center justify-content-center p-3">
		<div class="card shadow-sm login-card">
			<div class="card-body p-4 p-md-5">
				<div class="text-center mb-4">
					<div class="login-logo mb-2"><i class="bi bi-chat-dots-fill"></i></div>
					<h1 class="h3 mb-1">WASATextPlus</h1>
					<p class="text-body-secondary mb-0">Enter a username to start chatting.</p>
				</div>

				<ErrorMsg v-if="errormsg" :msg="errormsg"></ErrorMsg>

				<form @submit.prevent="login">
					<label for="username" class="form-label">Username</label>
					<input id="username" v-model="name" type="text" class="form-control form-control-lg"
						placeholder="Maria" minlength="3" maxlength="16" autocomplete="username" autofocus>
					<div class="form-text">3–16 letters, digits, <code>_</code> or <code>-</code>.</div>
					<button type="submit" class="btn btn-primary btn-lg w-100 mt-3" :disabled="!canSubmit">
						<span v-if="saving" class="spinner-border spinner-border-sm me-2"></span>
						Log in
					</button>
				</form>
			</div>
		</div>
	</div>
</template>

<style>
.login-page {
	min-height: 100vh;
}

.login-card {
	width: 100%;
	max-width: 420px;
}

.login-logo {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	width: 3.5rem;
	height: 3.5rem;
	border-radius: 1rem;
	background: var(--fc-accent-soft);
	color: var(--fc-accent);
	font-size: 1.6rem;
}
</style>
