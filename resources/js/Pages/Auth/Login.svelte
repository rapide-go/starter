<script>
  import { Link, useForm } from '@inertiajs/svelte';
  import AppLayout from '../../Layouts/AppLayout.svelte';

  const form = useForm({ email: '', password: '' });

  function submit(e) {
    e.preventDefault();
    $form.post('/login');
  }
</script>

<AppLayout title="Sign in">
  <div class="mx-auto max-w-md py-6">
    <div class="rounded-xl border border-zinc-200 bg-white p-6 shadow-xs">
      <h1 class="text-xl font-semibold tracking-tight">Sign in to Rapide</h1>
      <p class="mt-1 text-sm text-zinc-500">Enter your email and password to access your dashboard and blog.</p>

      {#if $form.errors.email}
        <div class="mt-4 rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">{$form.errors.email}</div>
      {/if}

      <form onsubmit={submit} class="mt-5 space-y-4">
        <div>
          <label for="email" class="block text-sm font-medium">Email</label>
          <input id="email" type="email" bind:value={$form.email} placeholder="ada@rapide.dev" required
            class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950" />
        </div>
        <div>
          <label for="password" class="block text-sm font-medium">Password</label>
          <input id="password" type="password" bind:value={$form.password} placeholder="••••••••" required
            class="mt-1.5 w-full rounded-md border border-zinc-200 px-3 py-2 text-sm focus:outline-2 focus:outline-zinc-950" />
        </div>
        <div class="flex items-center justify-between pt-1">
          <Link href="/forgot-password" class="text-xs text-zinc-500 hover:text-zinc-900">Forgot password?</Link>
          <button type="submit" disabled={$form.processing}
            class="rounded-md bg-zinc-950 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 disabled:opacity-50 transition cursor-pointer">
            {$form.processing ? 'Signing in…' : 'Sign in'}
          </button>
        </div>
        <p class="pt-2 text-center text-xs text-zinc-500">
          New here? <Link href="/register" class="font-medium text-zinc-900 underline">Create an account</Link>
        </p>
      </form>
    </div>
  </div>
</AppLayout>
