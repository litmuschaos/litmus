import React from 'react';
import { render, fireEvent, waitFor } from '@testing-library/react';
import { TestWrapper } from 'utils/testUtils';
import AccountSettingsOverviewProjectsController from '../AccountSettingsOverviewProjects';
import '@testing-library/jest-dom';

const mockOwnerProjectsRefetch = jest.fn();
const mockJoinedRefetch = jest.fn();
const mockInvitationsRefetch = jest.fn();
const mockGetUserWithProjectsRefetch = jest.fn();

window.matchMedia = jest.fn().mockImplementation(() => ({
  matches: false,
  addEventListener: jest.fn(),
  removeEventListener: jest.fn()
}));

jest.mock('@api/auth', () => ({
  useGetOwnerProjectsQuery: () => ({
    data: { data: [] },
    isLoading: false,
    refetch: mockOwnerProjectsRefetch
  }),
  useListInvitationsQuery: (params: { invitation_state: string }) =>
    params.invitation_state === 'Pending'
      ? {
          data: { data: [{ projectID: 'project-1', projectName: 'Shared Project', projectOwner: { name: 'Owner' } }] },
          isLoading: false,
          refetch: mockInvitationsRefetch
        }
      : { data: { data: [] }, isLoading: false, refetch: mockJoinedRefetch },
  useAcceptInvitationMutation: () => ({
    mutate: (_vars: unknown, options?: { onSuccess?: () => void }) => options?.onSuccess?.()
  })
}));
jest.mock('@views/UserCreatedProjects', () => ({ __esModule: true, default: () => null }));
jest.mock('@views/ProjectsJoined', () => ({ __esModule: true, default: () => null }));

describe('AccountSettingsOverviewProjectsController', () => {
  test('refetches the owned projects list after accepting an invitation', async () => {
    const { getByText } = render(
      <TestWrapper>
        <AccountSettingsOverviewProjectsController getUserWithProjectsRefetch={mockGetUserWithProjectsRefetch} />
      </TestWrapper>
    );

    fireEvent.click(getByText('acceptInvitation'));

    await waitFor(() => {
      expect(mockOwnerProjectsRefetch).toHaveBeenCalled();
    });
  });
});
