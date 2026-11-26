<script>
  import { Link, router } from '@inertiajs/svelte';
  import AppLayout from '../../Layouts/AppLayout.svelte';

  let { post, authorName = 'Unknown Author', canDelete = false } = $props();

  function formatDate(d) {
    if (!d) return '';
    return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
  }

  function destroyPost() {
    router.post(`/posts/${post.id}/delete`);
  }
</script>

<AppLayout title={post.title}>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <Link href="/" class="rounded-md px-3 py-1.5 text-sm font-medium text-zinc-700 hover:bg-zinc-100 transition">
        ← Back to Blog
      </Link>
      {#if canDelete}
        <button onclick={destroyPost} class="rounded-md bg-red-600 px-4 py-2 text-sm font-medium text-white hover:bg-red-700 transition cursor-pointer">
          Delete Post
        </button>
      {/if}
    </div>

    <article class="rounded-xl border border-zinc-200 bg-white shadow-xs">
      <div class="border-b border-zinc-100 p-6">
        <div class="flex items-center justify-between text-xs text-zinc-500">
          <span class="rounded-full border border-zinc-200 bg-zinc-100 px-2.5 py-0.5 font-medium text-zinc-800">
            {authorName}
          </span>
          <span>{formatDate(post.created_at)}</span>
        </div>
        <h1 class="mt-3 text-3xl font-bold tracking-tight">{post.title}</h1>
      </div>
      <div class="p-6 whitespace-pre-wrap leading-relaxed text-zinc-800">
        {post.body}
      </div>
    </article>
  </div>
</AppLayout>
