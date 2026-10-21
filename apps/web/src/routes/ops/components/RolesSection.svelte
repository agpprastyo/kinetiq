<script lang="ts">
  import type { CustomRole, GranularPermission } from "$lib/api";
  import RoleManager from "$lib/components/rbac/RoleManager.svelte";

  interface Props {
    roles: CustomRole[];
    loading: boolean;
    isSuperadmin: boolean;
    availableResources: Array<{ resource: string; label: string; actions: string[] }>;
    onSaveRole: (role: { id?: string; name: string; description?: string; permissions: GranularPermission[] }) => Promise<void>;
    onDeleteRole: (roleId: string, name: string) => Promise<void>;
  }

  let { roles, loading, isSuperadmin, availableResources, onSaveRole, onDeleteRole }: Props = $props();
</script>

<RoleManager
  title="Platform Staff Custom Roles & Matrix"
  description="Configure granular CRUD access policies across platform services."
  createButtonText="Create Staff Role"
  {roles}
  {loading}
  canManage={isSuperadmin}
  {availableResources}
  isDarkTheme={true}
  {onSaveRole}
  {onDeleteRole}
/>
