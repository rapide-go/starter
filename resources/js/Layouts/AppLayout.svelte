<script>
  import { Link, page, router } from '@inertiajs/svelte';

  let { title = 'Rapide', children } = $props();
  let user = $derived($page.props.auth?.user ?? null);
  let flash = $derived($page.props.flash?.status ?? '');

  function logout() {
    router.post('/logout');
  }
</script>

<svelte:head>
  <title>{title} — Rapide</title>
</svelte:head>

<div class="min-h-screen flex flex-col bg-white text-zinc-950">
  <header class="sticky top-0 z-20 border-b border-zinc-200 bg-white/90 backdrop-blur">
    <div class="mx-auto flex h-15 max-w-5xl items-center justify-between gap-4 px-5">
      <Link href="/" class="inline-flex items-center gap-2 font-bold tracking-tight text-zinc-950">
        <span class="h-2.5 w-2.5 rounded-full bg-zinc-950"></span>
        Rapide
      </Link>

      <nav class="mr-auto ml-6 flex items-center gap-5 text-sm font-medium text-zinc-500">
        <Link href="/" class="hover:text-zinc-950 transition">Blog</Link>
        <Link href="/contact" class="hover:text-zinc-950 transition">Contact</Link>
        {#if user}
          <Link href="/dashboard" class="hover:text-zinc-950 transition">Dashboard</Link>
        {/if}
        <a href="/_watch" class="hover:text-zinc-950 transition">Watch</a>
        <a href="/docs" class="hover:text-zinc-950 transition">API Docs</a>
      </nav>

      <div class="flex items-center gap-2">
        {#if user}
          <span class="rounded-full border border-zinc-200 bg-zinc-100 px-2.5 py-0.5 text-xs font-medium text-zinc-900">
            {user.name}
          </span>
          <Link href="/posts/new" class="rounded-md bg-zinc-950 px-3 py-1.5 text-xs font-medium text-white hover:bg-zinc-800 transition">
            New Post
          </Link>
          <button onclick={logout} class="rounded-md px-3 py-1.5 text-xs font-medium text-zinc-700 hover:bg-zinc-100 transition cursor-pointer">
            Logout
          </button>
        {:else}
          <Link href="/login" class="rounded-md px-3 py-1.5 text-xs font-medium text-zinc-700 hover:bg-zinc-100 transition">
            Sign in
          </Link>
          <Link href="/register" class="rounded-md bg-zinc-950 px-3 py-1.5 text-xs font-medium text-white hover:bg-zinc-800 transition">
            Get started
          </Link>
        {/if}
      </div>
    </div>
  </header>

  <main class="mx-auto w-full max-w-5xl flex-1 px-5 py-10">
    {#if flash}
      <div class="mb-6 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
        {flash}
      </div>
    {/if}
    {@render children()}
  </main>

  <footer class="border-t border-zinc-200 py-5 text-xs text-zinc-500">
    <div class="mx-auto flex max-w-5xl items-center justify-between px-5">
      <span>Built with Rapide — Go Generics · SQLite · Inertia + Svelte 5 + Tailwind v4</span>
      <Link href="/contact" class="hover:text-zinc-950 transition">Contact Us</Link>
    </div>
  </footer>
</div>
