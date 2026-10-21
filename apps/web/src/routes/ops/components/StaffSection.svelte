<script lang="ts">
  import type { PlatformStaffMember, CustomRole } from "$lib/api";
  import { UserPlus } from "lucide-svelte";
  import { userStore } from "$lib/user.svelte";

  interface Props {
    staffList: PlatformStaffMember[];
    roles: CustomRole[];
    loading: boolean;
    onOpenGrantModal: () => void;
    onRevokeStaff: (userId: string, email: string) => void;
  }

  let { staffList, roles, loading, onOpenGrantModal, onRevokeStaff }: Props = $props();
</script>

<div class="space-y-4 font-mono">
  <div class="flex items-center justify-between">
    <div>
      <h2 class="text-sm font-bold text-white">Platform Staff RBAC (Better-Auth Driven)</h2>
      <p class="text-xs text-zinc-500">Manage internal operators, engineers, and financial personnel.</p>
    </div>
    <button
      onclick={onOpenGrantModal}
      class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-bold bg-emerald-500 hover:bg-emerald-400 text-black cursor-pointer shadow-md"
    >
      <UserPlus class="w-3.5 h-3.5" />
      Add Staff Operator
    </button>
  </div>

  <div class="rounded-2xl border border-zinc-800 bg-zinc-950 overflow-hidden">
    <div class="overflow-x-auto">
      <table class="w-full text-left text-xs border-collapse">
        <thead>
          <tr class="border-b border-zinc-800 bg-zinc-900/60 text-zinc-400 text-[10px] uppercase">
            <th class="py-3 px-4">Operator Name</th>
            <th class="py-3 px-4">Email</th>
            <th class="py-3 px-4">Assigned Role</th>
            <th class="py-3 px-4">Role Description</th>
            <th class="py-3 px-4">Added Date</th>
            <th class="py-3 px-4 text-right">Revoke</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-zinc-800/60">
          {#if loading}
            <tr>
              <td colspan="6" class="py-8 text-center text-zinc-500">Loading staff members...</td>
            </tr>
          {:else}
            {#each staffList as s}
              <tr class="hover:bg-zinc-900/40 transition-colors">
                <td class="py-3.5 px-4 font-bold text-white">{s.name}</td>
                <td class="py-3.5 px-4 text-zinc-300">{s.email}</td>
                <td class="py-3.5 px-4">
                  <span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase {s.staffRole === 'superadmin' ? 'bg-rose-500/15 text-rose-400 border border-rose-500/30' : s.staffRole === 'ops' ? 'bg-blue-500/15 text-blue-400 border border-blue-500/30' : 'bg-zinc-800 text-zinc-300'}">
                    {s.roleName || s.staffRole}
                  </span>
                </td>
                <td class="py-3.5 px-4 text-zinc-400 text-xs truncate max-w-xs">{s.roleDescription || "-"}</td>
                <td class="py-3.5 px-4 text-zinc-500 text-[11px]">{new Date(s.createdAt).toLocaleDateString()}</td>
                <td class="py-3.5 px-4 text-right">
                  {#if s.id !== userStore.current?.id}
                    <button
                      onclick={() => onRevokeStaff(s.id, s.email)}
                      class="px-2 py-1 rounded text-xs font-bold bg-rose-500/15 text-rose-400 hover:bg-rose-500/30 border border-rose-500/30 cursor-pointer"
                    >
                      Revoke
                    </button>
                  {:else}
                    <span class="text-zinc-600 text-[11px]">(Self)</span>
                  {/if}
                </td>
              </tr>
            {/each}
          {/if}
        </tbody>
      </table>
    </div>
  </div>
</div>
