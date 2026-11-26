<script>
  import { Link, useForm } from '@inertiajs/svelte';
  import AppLayout from '../../Layouts/AppLayout.svelte';

  const form = useForm({ title: '', body: '' });

  function submit(e) {
    e.preventDefault();
    $form.post('/posts');
  }
</script>

<AppLayout title="New Post">
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <h1 class="text-3xl font-bold tracking-tight">Write a new post</h1>
      <Link href="/" class="rounded-md px-3 py-1.5 text-sm font-medium text-zinc-700 hover:bg-zinc-100 transition">Cancel</Link>
    </div>

    <div class="rounded-xl border border-zinc-200 bg-white p-6 shadow-xs">
      <h2 class="text-lg font-semibold">Post Details</h2>
      <p class="mt-1 text-sm text-zinc-500">Posts are stored in SQLite and cached automatically.</p>

      {#if $form.errors.general}
        <div class="mt-4 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{$form.errors.general}</div>
      {/if}

      <form onsubmit={submit} class="mt-5 space-y-4">
        <div>
          <label for="title" class="block text-sm font-medium">Title</label>
          <input id="title" type="text" bind:value={$form.title} placeholder="Building a Laravel-like framework in Go" required
            class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950" />
          {#if $form.errors.title}<p class="mt-1 text-xs text-red-600">{$form.errors.title}</p>{/if}
        </div>
        <div>
          <label for="body" class="block text-sm font-medium">Body</label>
          <textarea id="body" rows="6" bind:value={$form.body} placeholder="Write your article here…" required
            class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950"></textarea>
          {#if $form.errors.body}<p class="mt-1 text-xs text-red-600">{$form.errors.body}</p>{/if}
        </div>
        <div class="flex items-center justify-between pt-2">
          <span class="text-xs text-zinc-500">Published immediately</span>
          <button type="submit" disabled={$form.processing}
            class="rounded-md bg-zinc-950 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-50 transition cursor-pointer">
            {$form.processing ? 'Publishing…' : 'Publish Post'}
          </button>
        </div>
      </form>
    </div>
  </div>
</AppLayout>
