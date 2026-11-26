<script>
  import { useForm } from '@inertiajs/svelte';
  import AppLayout from '../Layouts/AppLayout.svelte';

  const form = useForm({ name: '', email: '', subject: '', message: '' });

  function submit(e) {
    e.preventDefault();
    $form.post('/contact', {
      onSuccess: () => $form.reset(),
    });
  }
</script>

<AppLayout title="Contact">
  <div class="space-y-6">
    <div>
      <h1 class="text-3xl font-bold tracking-tight">Contact us</h1>
      <p class="mt-1 text-sm text-zinc-500">Messages are saved directly to SQLite and appear in your Dashboard.</p>
    </div>

    <div class="rounded-xl border border-zinc-200 bg-white p-6 shadow-xs">
      <h2 class="text-lg font-semibold">Send a message</h2>
      <p class="mt-1 text-sm text-zinc-500">We typically respond within one business day.</p>

      {#if $form.errors.message}
        <div class="mt-4 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{$form.errors.message}</div>
      {/if}

      <form onsubmit={submit} class="mt-5 space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label for="name" class="block text-sm font-medium">Name</label>
            <input id="name" type="text" bind:value={$form.name} placeholder="Ada Lovelace" required
              class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950" />
          </div>
          <div>
            <label for="email" class="block text-sm font-medium">Email</label>
            <input id="email" type="email" bind:value={$form.email} placeholder="ada@rapide.dev" required
              class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950" />
          </div>
        </div>
        <div>
          <label for="subject" class="block text-sm font-medium">Subject</label>
          <input id="subject" type="text" bind:value={$form.subject} placeholder="Partnership inquiry" required
            class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950" />
        </div>
        <div>
          <label for="message" class="block text-sm font-medium">Message</label>
          <textarea id="message" rows="5" bind:value={$form.message} placeholder="Tell us how we can help…" required
            class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950"></textarea>
        </div>
        <div class="flex items-center justify-between pt-1">
          <span class="text-xs text-zinc-500">Stored in SQLite · visible on /dashboard</span>
          <button type="submit" disabled={$form.processing}
            class="rounded-md bg-zinc-950 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-50 transition cursor-pointer">
            {$form.processing ? 'Sending…' : 'Send message'}
          </button>
        </div>
      </form>
    </div>
  </div>
</AppLayout>
