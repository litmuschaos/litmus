import type { ProjectMember } from '@api/auth';
import { countActiveAcceptedOwners, getAuthErrorMessage, isActiveAcceptedOwner } from '../projectMembers';

describe('projectMembers utils', () => {
  const baseMember: ProjectMember = {
    userID: 'u1',
    username: 'owner-a',
    role: 'Owner',
    invitation: 'Accepted'
  };

  test('identifies active accepted owners including reactivated members (deactivatedAt=0)', () => {
    expect(isActiveAcceptedOwner(baseMember)).toBe(true);
    expect(isActiveAcceptedOwner({ ...baseMember, deactivatedAt: 0 })).toBe(true);
  });

  test('excludes deactivated, pending, declined, exited, and non-owner members', () => {
    expect(isActiveAcceptedOwner({ ...baseMember, deactivatedAt: 1700000000000 })).toBe(false);
    expect(isActiveAcceptedOwner({ ...baseMember, invitation: 'Pending' })).toBe(false);
    expect(isActiveAcceptedOwner({ ...baseMember, invitation: 'Declined' })).toBe(false);
    expect(isActiveAcceptedOwner({ ...baseMember, invitation: 'Exited' })).toBe(false);
    expect(isActiveAcceptedOwner({ ...baseMember, role: 'Editor' })).toBe(false);
    expect(isActiveAcceptedOwner(undefined)).toBe(false);
  });

  test('counts only active accepted owners in a project member list', () => {
    const members: ProjectMember[] = [
      baseMember,
      { ...baseMember, userID: 'u2', deactivatedAt: 0 },
      { ...baseMember, userID: 'u3', deactivatedAt: 1700000000000 },
      { ...baseMember, userID: 'u4', invitation: 'Pending' },
      { ...baseMember, userID: 'u5', role: 'Editor' }
    ];

    expect(countActiveAcceptedOwners(members)).toBe(2);
    expect(countActiveAcceptedOwners(undefined)).toBe(0);
  });

  test('extracts readable error messages from auth API error payloads', () => {
    expect(getAuthErrorMessage({ errorDescription: 'A project must have at least one active owner' }, 'fallback')).toBe(
      'A project must have at least one active owner'
    );
    expect(getAuthErrorMessage({ message: 'User is not a part of your project' }, 'fallback')).toBe(
      'User is not a part of your project'
    );
    expect(getAuthErrorMessage({ error: 'invalid_request' }, 'fallback')).toBe('invalid_request');
    expect(getAuthErrorMessage('plain text error', 'fallback')).toBe('plain text error');
    expect(getAuthErrorMessage(null, 'fallback')).toBe('fallback');
  });
});
