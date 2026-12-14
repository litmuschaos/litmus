import '@testing-library/jest-dom';
import React from 'react';
import { fireEvent, render, RenderResult, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import { AppStoreContext } from '@context';
import { StringsContext } from '@strings';
import strings from 'strings/strings.en.yaml';
import type { ProjectMember } from '@api/auth';
import UpdateMemberRoleController from '@controllers/UpdateMemberRole';
import LeaveProjectController from '@controllers/LeaveProject';
import ActiveMembersTableView from '../ActiveMembersTable';

const mockReplace = jest.fn();
const mockShowSuccess = jest.fn();
const mockShowError = jest.fn();
const mockUpdateMemberRoleMutate = jest.fn();
const mockLeaveProjectMutate = jest.fn();
const mockRemoveInvitationMutate = jest.fn();

let capturedUpdateRoleOptions: {
  onSuccess?: (data: unknown, vars: unknown) => void;
  onError?: (err: unknown) => void;
} = {};
let capturedLeaveProjectOptions: { onSuccess?: (data: unknown) => void; onError?: (err: unknown) => void } = {};

jest.mock('react-router-dom', () => ({
  ...jest.requireActual('react-router-dom'),
  useParams: () => ({ projectID: 'proj-1', accountID: 'owner-a' }),
  useHistory: () => ({ replace: mockReplace, push: jest.fn() })
}));

jest.mock('@harnessio/uicore', () => {
  const actual = jest.requireActual('@harnessio/uicore');
  return {
    ...actual,
    useToaster: () => ({
      showSuccess: mockShowSuccess,
      showError: mockShowError
    })
  };
});

jest.mock('@api/auth', () => ({
  ...jest.requireActual('@api/auth'),
  useUpdateMemberRoleMutation: (
    _props: unknown,
    options?: { onSuccess?: (data: unknown, vars: unknown) => void; onError?: (err: unknown) => void }
  ) => {
    capturedUpdateRoleOptions = options ?? {};
    return { mutate: mockUpdateMemberRoleMutate, isLoading: false };
  },
  useLeaveProjectMutation: (
    _props: unknown,
    options?: { onSuccess?: (data: unknown) => void; onError?: (err: unknown) => void }
  ) => {
    capturedLeaveProjectOptions = options ?? {};
    return { mutate: mockLeaveProjectMutate, isLoading: false };
  },
  useRemoveInvitationMutation: () => ({
    mutate: mockRemoveInvitationMutate,
    isLoading: false
  })
}));

function renderWithContext(
  ui: React.ReactElement,
  overrides?: {
    userID?: string;
    projectID?: string;
    projectRole?: string;
    updateAppStore?: jest.Mock;
  }
): RenderResult & { updateAppStore: jest.Mock } {
  const updateAppStore = overrides?.updateAppStore ?? jest.fn();
  const getString = (key: string): string => key;

  const result = render(
    <AppStoreContext.Provider
      value={{
        projectID: overrides?.projectID ?? 'proj-1',
        projectName: 'Test Project',
        projectRole: overrides?.projectRole ?? 'Owner',
        currentUserInfo: {
          ID: overrides?.userID ?? 'owner-a',
          username: 'owner-a',
          userRole: 'admin'
        },
        renderUrl: '/account/owner-a',
        matchPath: '/account/:accountID',
        updateAppStore
      }}
    >
      <StringsContext.Provider value={{ data: strings as never, getString }}>
        <BrowserRouter>{ui}</BrowserRouter>
      </StringsContext.Provider>
    </AppStoreContext.Provider>
  );

  return { ...result, updateAppStore };
}

describe('ActiveMembersTableView and owner membership controllers', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    localStorage.clear();
    capturedUpdateRoleOptions = {};
    capturedLeaveProjectOptions = {};
  });

  test('renders options menu on Owner rows instead of hiding Owner actions', () => {
    const members: ProjectMember[] = [
      {
        userID: 'owner-a',
        username: 'owner-a',
        name: 'Owner A',
        email: 'a@test.com',
        role: 'Owner',
        invitation: 'Accepted'
      },
      {
        userID: 'owner-b',
        username: 'owner-b',
        name: 'Owner B',
        email: 'b@test.com',
        role: 'Owner',
        invitation: 'Accepted'
      },
      {
        userID: 'editor-c',
        username: 'editor-c',
        name: 'Editor C',
        email: 'c@test.com',
        role: 'Editor',
        invitation: 'Accepted'
      }
    ];

    renderWithContext(
      <ActiveMembersTableView activeMembers={members} isLoading={false} getMembersRefetch={jest.fn()} />
    );

    const actionButtons = screen.getAllByRole('button');
    expect(actionButtons).toHaveLength(3);
  });

  test('self-demotion updates localStorage and AppStore role immediately and redirects to dashboard', () => {
    const updateAppStore = jest.fn();
    const handleClose = jest.fn();
    const getMembersRefetch = jest.fn();

    renderWithContext(
      <UpdateMemberRoleController
        userID="owner-a"
        username="owner-a"
        currentRole="Owner"
        handleClose={handleClose}
        getMembersRefetch={getMembersRefetch}
      />,
      { updateAppStore }
    );

    capturedUpdateRoleOptions.onSuccess?.(
      { message: 'successful' },
      {
        body: { projectID: 'proj-1', userID: 'owner-a', role: 'Editor' }
      }
    );

    expect(mockShowSuccess).toHaveBeenCalledWith('memberRoleUpdatedSuccess');
    expect(handleClose).toHaveBeenCalled();
    expect(localStorage.getItem('projectRole')).toBe('Editor');
    expect(updateAppStore).toHaveBeenCalledWith({ projectRole: 'Editor' });
    expect(mockReplace).toHaveBeenCalledWith(expect.stringContaining('/dashboard'));
    expect(getMembersRefetch).not.toHaveBeenCalled();
  });

  test('updating another owner role refetches members without changing current user role', () => {
    const updateAppStore = jest.fn();
    const handleClose = jest.fn();
    const getMembersRefetch = jest.fn();

    renderWithContext(
      <UpdateMemberRoleController
        userID="owner-b"
        username="owner-b"
        currentRole="Owner"
        handleClose={handleClose}
        getMembersRefetch={getMembersRefetch}
      />,
      { updateAppStore }
    );

    capturedUpdateRoleOptions.onSuccess?.(
      { message: 'successful' },
      {
        body: { projectID: 'proj-1', userID: 'owner-b', role: 'Viewer' }
      }
    );

    expect(getMembersRefetch).toHaveBeenCalled();
    expect(updateAppStore).not.toHaveBeenCalled();
    expect(mockReplace).not.toHaveBeenCalled();
  });

  test('UpdateMemberRole error shows backend error message and refreshes member list', () => {
    const handleClose = jest.fn();
    const getMembersRefetch = jest.fn();

    renderWithContext(
      <UpdateMemberRoleController
        userID="owner-a"
        username="owner-a"
        currentRole="Owner"
        handleClose={handleClose}
        getMembersRefetch={getMembersRefetch}
      />
    );

    capturedUpdateRoleOptions.onError?.({
      errorDescription: 'A project must have at least one active owner'
    });

    expect(mockShowError).toHaveBeenCalledWith('A project must have at least one active owner');
    expect(getMembersRefetch).toHaveBeenCalled();
    expect(handleClose).toHaveBeenCalled();
  });

  test('LeaveProject clears active project selection and invokes onLeaveSuccess and refetches', () => {
    localStorage.setItem('projectID', 'proj-1');
    localStorage.setItem('projectRole', 'Owner');

    const updateAppStore = jest.fn();
    const handleClose = jest.fn();
    const onLeaveSuccess = jest.fn();
    const getOwnerProjectsRefetch = jest.fn();
    const projectsJoinedRefetch = jest.fn();
    const getUserWithProjectsRefetch = jest.fn();

    renderWithContext(
      <LeaveProjectController
        projectID="proj-1"
        handleClose={handleClose}
        getOwnerProjectsRefetch={getOwnerProjectsRefetch}
        projectsJoinedRefetch={projectsJoinedRefetch}
        getUserWithProjectsRefetch={getUserWithProjectsRefetch}
        onLeaveSuccess={onLeaveSuccess}
      />,
      { updateAppStore }
    );

    fireEvent.click(screen.getByText('confirm'));
    expect(mockLeaveProjectMutate).toHaveBeenCalledWith({
      body: { projectID: 'proj-1', userID: 'owner-a' }
    });

    capturedLeaveProjectOptions.onSuccess?.({ message: 'successful' });

    expect(mockShowSuccess).toHaveBeenCalledWith('leaveProjectSuccess');
    expect(localStorage.getItem('projectID')).toBe('');
    expect(localStorage.getItem('projectRole')).toBe('');
    expect(updateAppStore).toHaveBeenCalledWith({ projectID: '', projectName: '', projectRole: '' });
    expect(getOwnerProjectsRefetch).toHaveBeenCalled();
    expect(projectsJoinedRefetch).toHaveBeenCalled();
    expect(getUserWithProjectsRefetch).toHaveBeenCalled();
    expect(handleClose).toHaveBeenCalled();
    expect(onLeaveSuccess).toHaveBeenCalled();
  });
});
