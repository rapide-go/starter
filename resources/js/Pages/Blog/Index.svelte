<script>
  import { Link } from '@inertiajs/svelte';
  import AppLayout from '../../Layouts/AppLayout.svelte';

  let { posts = [] } = $props();

  function formatDate(d) {
    if (!d) return '';
    return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
  }
</script>

<AppLayout title="Blog">
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-3xl font-bold tracking-tight">Rapide Blog</h1>
        <p class="mt-1 text-sm text-zinc-500">Single-binary Go generics framework with SQLite &amp; Inertia + Svelte 5.</p>
      </div>
      <Link href="/posts/new" class="rounded-md bg-zinc-950 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 transition">
        New Post
      </Link>
    </div>

    {#if posts.length > 0}
      <div class="grid gap-5 sm:grid-cols-2">
        {#each posts as post (post.id)}
          <div class="flex flex-col justify-between rounded-xl border border-zinc-200 bg-white shadow-xs">
            <div class="p-6">
              <p class="text-xs text-zinc-500">{formatDate(post.created_at)}</p>
              <h2 class="mt-1 text-lg font-semibold tracking-tight">{post.title}</h2>
              <p class="mt-2 line-clamp-3 text-sm text-zinc-600">{post.body}</p>
            </div>
            <div class="flex items-center justify-between border-t border-zinc-100 px-6 py-3">
              <span class="rounded-full border border-zinc-200 bg-zinc-100 px-2.5 py-0.5 text-xs font-medium text-zinc-800">Article</span>
              <Link href={`/posts/${post.slug}`} class="text-xs font-medium text-zinc-900 hover:underline">
                Read more →
              </Link>
            </div>
          </div>
        {/each}
      </div>
    {:else}
      <div class="rounded-xl border border-zinc-200 bg-white p-8 shadow-xs">
        <h2 class="text-lg font-semibold">No posts yet</h2>
        <p class="mt-1 text-sm text-zinc-500">Sign in and publish the first post to your SQLite-backed Rapide blog.</p>
        <div class="mt-5">
          <Link href="/posts/new" class="inline-block rounded-md bg-zinc-950 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 transition">
            Write a post
          </Link>
        </div>
      </div>
    {/if}
  </div>
</AppLayout>
