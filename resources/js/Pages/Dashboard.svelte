<script>
  import { Link, page } from '@inertiajs/svelte';
  import AppLayout from '../Layouts/AppLayout.svelte';

  let { totalPosts = 0, myPosts = 0, totalContacts = 0, recentPosts = [], contacts = [] } = $props();
  let user = $derived($page.props.auth?.user);

  function formatDate(d) {
    if (!d) return '';
    return new Date(d).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
  }
</script>

<AppLayout title="Dashboard">
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-3xl font-bold tracking-tight">Dashboard</h1>
        {#if user}
          <p class="mt-1 text-sm text-zinc-500">Signed in as {user.name} ({user.email})</p>
        {/if}
      </div>
      <Link href="/posts/new" class="rounded-md bg-zinc-950 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-800 transition">
        New Post
      </Link>
    </div>

    <div class="grid gap-5 sm:grid-cols-3">
      <div class="rounded-xl border border-zinc-200 bg-white p-5 shadow-xs">
        <p class="text-xs font-medium text-zinc-500">Total Posts</p>
        <p class="mt-1 text-3xl font-bold tracking-tight">{totalPosts}</p>
        <p class="mt-1 text-xs text-zinc-500">Published in SQLite</p>
      </div>
      <div class="rounded-xl border border-zinc-200 bg-white p-5 shadow-xs">
        <p class="text-xs font-medium text-zinc-500">Your Posts</p>
        <p class="mt-1 text-3xl font-bold tracking-tight">{myPosts}</p>
        <p class="mt-1 text-xs text-zinc-500">Authored by you</p>
      </div>
      <div class="rounded-xl border border-zinc-200 bg-white p-5 shadow-xs">
        <p class="text-xs font-medium text-zinc-500">Contact Messages</p>
        <p class="mt-1 text-3xl font-bold tracking-tight">{totalContacts}</p>
        <p class="mt-1 text-xs text-zinc-500">Submitted via /contact</p>
      </div>
    </div>

    <div class="rounded-xl border border-zinc-200 bg-white p-6 shadow-xs">
      <h2 class="text-lg font-semibold">Recent Posts</h2>
      <p class="mt-0.5 text-sm text-zinc-500">Latest articles across your blog.</p>

      {#if recentPosts.length > 0}
        <div class="mt-4 overflow-x-auto">
          <table class="w-full text-left text-sm">
            <thead class="border-b border-zinc-200 text-xs text-zinc-500">
              <tr>
                <th class="py-2.5 font-medium">Title</th>
                <th class="py-2.5 font-medium">Status</th>
                <th class="py-2.5 font-medium">Published</th>
                <th class="py-2.5"></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-zinc-100">
              {#each recentPosts as post (post.id)}
                <tr>
                  <td class="py-3 font-medium">
                    <Link href={`/posts/${post.slug}`} class="hover:underline">{post.title}</Link>
                  </td>
                  <td class="py-3">
                    <span class="rounded-full border border-zinc-200 bg-zinc-100 px-2 py-0.5 text-xs font-medium">Published</span>
                  </td>
                  <td class="py-3 text-zinc-500">{formatDate(post.created_at)}</td>
                  <td class="py-3 text-right">
                    <Link href={`/posts/${post.slug}`} class="text-xs font-medium text-zinc-700 hover:text-zinc-950">View</Link>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {:else}
        <p class="mt-4 text-sm text-zinc-500">No posts yet. Create your first article to see it here.</p>
      {/if}
    </div>

    <div class="rounded-xl border border-zinc-200 bg-white p-6 shadow-xs">
      <h2 class="text-lg font-semibold">Recent Contact Inquiries</h2>
      <p class="mt-0.5 text-sm text-zinc-500">Latest submissions from the /contact form.</p>

      {#if contacts.length > 0}
        <div class="mt-4 overflow-x-auto">
          <table class="w-full text-left text-sm">
            <thead class="border-b border-zinc-200 text-xs text-zinc-500">
              <tr>
                <th class="py-2.5 font-medium">From</th>
                <th class="py-2.5 font-medium">Subject</th>
                <th class="py-2.5 font-medium">Message</th>
                <th class="py-2.5 font-medium">Received</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-zinc-100">
              {#each contacts as c (c.id)}
                <tr>
                  <td class="py-3">
                    <div class="font-medium">{c.name}</div>
                    <div class="text-xs text-zinc-500">{c.email}</div>
                  </td>
                  <td class="py-3">{c.subject}</td>
                  <td class="py-3 text-zinc-600">{c.message}</td>
                  <td class="py-3 text-zinc-500">{formatDate(c.created_at)}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {:else}
        <p class="mt-4 text-sm text-zinc-500">
          No contact messages yet. Try submitting the <Link href="/contact" class="underline">contact form</Link>.
        </p>
      {/if}
    </div>
  </div>
</AppLayout>
