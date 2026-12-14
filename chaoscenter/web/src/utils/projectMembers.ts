import type { ProjectMember } from '@api/auth';
import { PermissionGroup } from '@models';

export function isActiveAcceptedOwner(member: ProjectMember | undefined): boolean {
  if (!member) return false;
  if (member.role !== PermissionGroup.OWNER || member.invitation !== 'Accepted') {
    return false;
  }
  return !member.deactivatedAt || member.deactivatedAt === 0;
}

export function countActiveAcceptedOwners(members: ProjectMember[] | undefined): number {
  if (!members) return 0;
  return members.filter(isActiveAcceptedOwner).length;
}

interface AuthErrorPayload {
  errorDescription?: string;
  message?: string;
  error?: string;
}

export function getAuthErrorMessage(err: unknown, fallback: string): string {
  if (typeof err === 'string' && err.trim() !== '') {
    return err;
  }
  if (err && typeof err === 'object') {
    const payload = err as AuthErrorPayload;
    if (payload.errorDescription) return payload.errorDescription;
    if (payload.message) return payload.message;
    if (payload.error) return payload.error;
  }
  return fallback;
}
