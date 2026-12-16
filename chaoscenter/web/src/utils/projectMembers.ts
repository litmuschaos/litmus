import type { ProjectMember } from '@api/auth';
import { PermissionGroup } from '@models';

export const isActiveAcceptedOwner = (member?: ProjectMember): boolean =>
  member?.role === PermissionGroup.OWNER && member.invitation === 'Accepted' && !member.deactivatedAt;

export const countActiveAcceptedOwners = (members?: ProjectMember[]): number =>
  (members ?? []).filter(isActiveAcceptedOwner).length;

interface AuthErrorPayload {
  errorDescription?: string;
  message?: string;
  error?: string;
}

export const getAuthErrorMessage = (err: unknown, fallback: string): string => {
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
};
