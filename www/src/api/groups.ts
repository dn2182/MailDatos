import { api } from "./client";

export interface Group {
  id: string;
  domain_id: string;
  domain_name: string;
  local_part: string;
  display_name: string;
  is_active: boolean;
  member_count: number;
  created_at: string;
}

export interface GroupMember {
  mailbox_id: string;
  local_part: string;
  display_name: string;
  is_active: boolean;
  forward_to: string | null;
  forward_keep_copy: boolean;
  added_at: string;
}

export interface GroupDetail {
  id: string;
  domain_id: string;
  domain_name: string;
  local_part: string;
  display_name: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
  members: GroupMember[];
}

export function listGroups(domainId?: string): Promise<Group[]> {
  const q = domainId ? `?domain_id=${encodeURIComponent(domainId)}` : "";
  return api<Group[]>(`/groups${q}`);
}

export function getGroup(id: string): Promise<GroupDetail> {
  return api<GroupDetail>(`/groups/${id}`);
}

export function createGroup(input: {
  domain_id: string;
  local_part: string;
  display_name?: string;
}): Promise<{ id: string }> {
  return api<{ id: string }>("/groups", {
    method: "POST",
    body: JSON.stringify(input),
  });
}

export function updateGroup(
  id: string,
  input: { display_name?: string; is_active?: boolean },
): Promise<void> {
  return api<void>(`/groups/${id}`, {
    method: "PATCH",
    body: JSON.stringify(input),
  });
}

export function deleteGroup(id: string): Promise<void> {
  return api<void>(`/groups/${id}`, { method: "DELETE" });
}

export function addGroupMember(
  groupId: string,
  mailboxId: string,
): Promise<void> {
  return api<void>(`/groups/${groupId}/members`, {
    method: "POST",
    body: JSON.stringify({ mailbox_id: mailboxId }),
  });
}

export function removeGroupMember(
  groupId: string,
  mailboxId: string,
): Promise<void> {
  return api<void>(`/groups/${groupId}/members/${mailboxId}`, {
    method: "DELETE",
  });
}
