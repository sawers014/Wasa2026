<script>
export default {
	data() {
		return {
			theme: localStorage.getItem('theme') ||
				(window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'),
		}
	},
	watch: {
		theme: {
			immediate: true,
			handler(value) {
				document.documentElement.setAttribute('data-bs-theme', value)
				localStorage.setItem('theme', value)
			},
		},
	},
	mounted() {
		window.addEventListener('session-expired', this.onSessionExpired)
	},
	beforeUnmount() {
		window.removeEventListener('session-expired', this.onSessionExpired)
	},
	methods: {
		toggleTheme() {
			this.theme = this.theme === 'dark' ? 'light' : 'dark'
		},
		onSessionExpired() {
			if (this.$route.path !== '/login') {
				this.$router.push('/login')
			}
		},
	},
}
</script>

<template>
	<RouterView/>
</template>

<style>
</style>
