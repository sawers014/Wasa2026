<script>
export default {
	props: {
		name: {type: String, default: ''},
		photoUrl: {type: String, default: ''},
		size: {type: Number, default: 40},
	},
	data() {
		return {failed: false}
	},
	computed: {
		initials() {
			const words = this.name.trim().split(/\s+/).filter(Boolean)
			if (words.length === 0) return '?'
			if (words.length === 1) return words[0].slice(0, 1).toUpperCase()
			return (words[0][0] + words[words.length - 1][0]).toUpperCase()
		},
		style() {
			return {
				width: `${this.size}px`,
				height: `${this.size}px`,
				fontSize: `${Math.max(11, Math.round(this.size * 0.4))}px`,
			}
		},
	},
	watch: {
		photoUrl() {
			this.failed = false
		},
	},
}
</script>

<template>
	<span class="avatar rounded-circle flex-shrink-0" :style="style" :title="name">
		<img v-if="photoUrl && !failed" :src="photoUrl" :alt="name" @error="failed = true">
		<span v-else>{{ initials }}</span>
	</span>
</template>

<style>
.avatar {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	overflow: hidden;
	background: var(--fc-accent-soft);
	color: var(--fc-accent);
	font-weight: 600;
	user-select: none;
}

.avatar img {
	width: 100%;
	height: 100%;
	object-fit: cover;
}
</style>
