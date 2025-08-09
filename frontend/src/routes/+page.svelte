<!-- 
	Main page component for the SvelteKit application
	Displays a simple greeting message as requested
-->
<script lang="ts">
	// No complex logic needed - just display the greeting
</script>

<main class="container">
	<h1 class="greeting">Hello Yashraj</h1>
</main>

<style>
	/* 
		Minimal, clean styling for optimal performance
		Industrial-grade CSS with proper indentation
	*/
	
	.container {
		/* Center content both horizontally and vertically */
		display: flex;
		justify-content: center;
		align-items: center;
		min-height: 100vh;
		margin: 0;
		padding: 0;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
	}

	.greeting {
		/* Typography styling for the greeting */
		font-size: 3.5rem;
		font-weight: 700;
		color: white;
		text-align: center;
		margin: 0;
		padding: 2rem;
		border-radius: 1rem;
		background: rgba(255, 255, 255, 0.1);
		backdrop-filter: blur(10px);
		box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
		text-shadow: 0 2px 4px rgba(0, 0, 0, 0.3);
	}
</style>
