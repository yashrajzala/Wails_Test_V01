<!-- 
	Main layout component for SvelteKit application
	Provides consistent structure across all pages
-->
<script lang="ts">
	// Import global styles
	import '../app.css';
</script>

<!-- 
	Slot for page content - SvelteKit will inject page content here
	This creates a modular, scalable architecture
-->
<slot />
