<script>
  import { Link, useForm } from '@inertiajs/svelte';
  import AppLayout from '../../Layouts/AppLayout.svelte';

  let { sent = '', devLink = '', error = '' } = $props();
  const form = useForm({ email: '' });

  function submit(e) {
    e.preventDefault();
    $form.post('/forgot-password');
  }
</script>

<AppLayout title="Forgot password">
  <div class="mx-auto max-w-md py-6">
    <div class="rounded-xl border border-zinc-200 bg-white p-6 shadow-xs">
      <h1 class="text-xl font-semibold tracking-tight">Forgot your password?</h1>
      <p class="mt-1 text-sm text-zinc-500">Enter your email and we'll generate a 30-minute signed reset link.</p>

      {#if error || $form.errors.email}
        <div class="mt-4 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{error || $form.errors.email}</div>
      {/if}
      {#if sent}
        <div class="mt-4 rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800">{sent}</div>
        {#if devLink}
          <div class="mt-3 rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-3 text-xs text-zinc-700">
            <strong>Dev preview:</strong>
            <Link href={devLink} class="ml-1 underline break-all">Click here to reset password</Link>
          </div>
        {/if}
      {/if}

      <form onsubmit={submit} class="mt-5 space-y-4">
        <div>
          <label for="email" class="block text-sm font-medium">Email</label>
          <input id="email" type="email" bind:value={$form.email} placeholder="ada@rapide.dev" required
            class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950" />
        </div>
        <div class="flex items-center justify-between pt-1">
          <Link href="/login" class="text-xs text-zinc-500 hover:text-zinc-900">Back to sign in</Link>
          <button type="submit" disabled={$form.processing}
            class="rounded-md bg-zinc-950 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-50 transition cursor-pointer">
            Send reset link
          </button>
        </div>
      </form>
    </div>
  </div>
</AppLayout>
