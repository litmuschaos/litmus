import type { ProjectMember } from '@api/auth';
import { countActiveAcceptedOwners, getAuthErrorMessage, isActiveAcceptedOwner } from '../projectMembers';

describe('projectMembers utils', () => {
  const owner: ProjectMember = { invitation: 'Accepted', role: 'Owner', userID: 'u1', username: 'owner-a' };
  const reactivated = { ...owner, deactivatedAt: 0, userID: 'u2' };
  const deactivated = { ...owner, deactivatedAt: 1700000000000, userID: 'u3' };
  const pending: ProjectMember = { ...owner, invitation: 'Pending', userID: 'u4' };
  const editor: ProjectMember = { ...owner, role: 'Editor', userID: 'u5' };

  test('identifies active accepted owners including reactivated members (deactivatedAt=0)', () => {
    expect(isActiveAcceptedOwner(owner)).toBe(true);
    expect(isActiveAcceptedOwner(reactivated)).toBe(true);
  });

  test('excludes deactivated, pending, declined, exited, and non-owner members', () => {
    expect(isActiveAcceptedOwner(deactivated)).toBe(false);
    expect(isActiveAcceptedOwner(pending)).toBe(false);
    expect(isActiveAcceptedOwner({ ...owner, invitation: 'Declined' })).toBe(false);
    expect(isActiveAcceptedOwner({ ...owner, invitation: 'Exited' })).toBe(false);
    expect(isActiveAcceptedOwner(editor)).toBe(false);
    expect(isActiveAcceptedOwner(undefined)).toBe(false);
  });

  test('counts only active accepted owners in a project member list', () => {
    const members = [owner, reactivated, deactivated, pending, editor];
    const noOwners = 0;
    expect(countActiveAcceptedOwners(members)).toBe(2);
    expect(countActiveAcceptedOwners(undefined)).toBe(noOwners);
  });

  test('extracts readable error messages from auth API error payloads', () => {
    const errorDescription = 'A project must have at least one active owner';
    const message = 'User is not a part of your project';
    expect(getAuthErrorMessage({ errorDescription }, 'fallback')).toBe(errorDescription);
    expect(getAuthErrorMessage({ message }, 'fallback')).toBe(message);
    expect(getAuthErrorMessage({ error: 'invalid_request' }, 'fallback')).toBe('invalid_request');
    expect(getAuthErrorMessage('plain text error', 'fallback')).toBe('plain text error');
    expect(getAuthErrorMessage(null, 'fallback')).toBe('fallback');
  });
});
