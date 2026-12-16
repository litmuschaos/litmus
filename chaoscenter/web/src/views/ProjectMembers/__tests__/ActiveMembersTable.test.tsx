import React from 'react';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import { AppStoreContext } from '@context';
import { StringsContext } from '@strings';
import strings from 'strings/strings.en.yaml';
import * as auth from '@api/auth';
import { UpdateMemberRoleController } from '@controllers/UpdateMemberRole';
import LeaveProjectController from '@controllers/LeaveProject';
import ActiveMembersTableView from '../ActiveMembersTable';

const mockReplace = jest.fn();
const mockShowSuccess = jest.fn();
const mockShowError = jest.fn();
const mockUpdateAppStore = jest.fn();
const mockUpdateMemberRoleMutate = jest.fn();
const mockLeaveProjectMutate = jest.fn();
const mockRemoveInvitationMutate = jest.fn();

jest.mock('react-router-dom', () => {
  const useHistory = jest.fn(() => ({ push: jest.fn(), replace: mockReplace }));
  const useParams = jest.fn(() => ({ accountID: 'owner-a', projectID: 'proj-1' }));
  return { ...jest.requireActual('react-router-dom'), useHistory, useParams };
});

jest.mock('@harnessio/uicore', () => {
  const useToaster = jest.fn(() => ({ showError: mockShowError, showSuccess: mockShowSuccess }));
  return { ...jest.requireActual('@harnessio/uicore'), useToaster };
});

jest.mock('@api/auth', () => {
  const actual = jest.requireActual('@api/auth');
  const useLeaveProjectMutation = jest.fn(() => ({ isLoading: false, mutate: mockLeaveProjectMutate }));
  const useRemoveInvitationMutation = jest.fn(() => ({ isLoading: false, mutate: mockRemoveInvitationMutate }));
  const useUpdateMemberRoleMutation = jest.fn(() => ({ isLoading: false, mutate: mockUpdateMemberRoleMutate }));
  return { ...actual, useLeaveProjectMutation, useRemoveInvitationMutation, useUpdateMemberRoleMutation };
});

const renderWithContext = (ui: React.ReactElement): void => {
  const getString = (key: string): string => key;
  const currentUserInfo = { ID: 'owner-a', userRole: 'admin', username: 'owner-a' };
  const project = { projectID: 'proj-1', projectName: 'Test Project', projectRole: 'Owner' };
  const route = { matchPath: '/account/:accountID', renderUrl: '/account/owner-a' };
  const store = { ...project, ...route, currentUserInfo, updateAppStore: mockUpdateAppStore };
  const view = (
    <AppStoreContext.Provider value={store}>
      <StringsContext.Provider value={{ data: strings as never, getString }}>
        <BrowserRouter>{ui}</BrowserRouter>
      </StringsContext.Provider>
    </AppStoreContext.Provider>
  );

  render(view);
};

describe('ActiveMembersTableView and owner membership controllers', () => {
  const selfDemotion = { body: { projectID: 'proj-1', role: 'Editor', userID: 'owner-a' } } as const;
  const handleClose = jest.fn();
  const getMembersRefetch = jest.fn();

  const renderRoleEditor = (userID: string): Parameters<typeof auth.useUpdateMemberRoleMutation>[1] => {
    const props = { getMembersRefetch, handleClose, userID, username: userID };
    renderWithContext(<UpdateMemberRoleController {...props} currentRole="Owner" />);
    const [, options] = jest.mocked(auth.useUpdateMemberRoleMutation).mock.lastCall;
    return options;
  };

  beforeEach(() => {
    jest.clearAllMocks();
    localStorage.clear();
  });

  test('renders options menu on Owner rows instead of hiding Owner actions', () => {
    const member = (userID: string, name: string, role: auth.ProjectMember['role']): auth.ProjectMember => {
      const email = `${userID}@example.com`;
      return { email, invitation: 'Accepted', name, role, userID, username: userID };
    };
    const ownerA = member('owner-a', 'Owner A', 'Owner');
    const ownerB = member('owner-b', 'Owner B', 'Owner');
    const editor = member('editor-c', 'Editor C', 'Editor');
    const members = [ownerA, ownerB, editor];

    const table = (
      <ActiveMembersTableView activeMembers={members} isLoading={false} getMembersRefetch={getMembersRefetch} />
    );
    renderWithContext(table);

    expect(screen.getAllByRole('button')).toHaveLength(members.length);
  });

  test('self-demotion updates localStorage and AppStore role immediately and redirects to dashboard', () => {
    const options = renderRoleEditor('owner-a');

    options?.onSuccess?.({ message: 'successful' }, selfDemotion, undefined);

    expect(mockShowSuccess).toHaveBeenCalledWith('memberRoleUpdatedSuccess');
    expect(handleClose).toHaveBeenCalled();
    expect(localStorage.getItem('projectRole')).toBe('Editor');
    expect(mockUpdateAppStore).toHaveBeenCalledWith({ projectRole: 'Editor' });
    expect(mockReplace).toHaveBeenCalledWith(expect.stringContaining('/dashboard'));
    expect(getMembersRefetch).not.toHaveBeenCalled();
  });

  test('updating another owner role refetches members without changing current user role', () => {
    const options = renderRoleEditor('owner-b');

    const body = { projectID: 'proj-1', role: 'Viewer', userID: 'owner-b' } as const;
    options?.onSuccess?.({ message: 'successful' }, { body }, undefined);

    expect(getMembersRefetch).toHaveBeenCalled();
    expect(mockUpdateAppStore).not.toHaveBeenCalled();
    expect(mockReplace).not.toHaveBeenCalled();
  });

  test('UpdateMemberRole error shows backend error message and refreshes member list', () => {
    const options = renderRoleEditor('owner-a');

    const errorDescription = 'A project must have at least one active owner';
    options?.onError?.({ errorDescription }, selfDemotion, undefined);

    expect(mockShowError).toHaveBeenCalledWith(errorDescription);
    expect(getMembersRefetch).toHaveBeenCalled();
    expect(handleClose).toHaveBeenCalled();
  });

  test('LeaveProject clears active project selection and invokes onLeaveSuccess and refetches', async () => {
    localStorage.setItem('projectID', 'proj-1');
    localStorage.setItem('projectRole', 'Owner');

    const onLeaveSuccess = jest.fn();
    const getOwnerProjectsRefetch = jest.fn();
    const projectsJoinedRefetch = jest.fn();
    const getUserWithProjectsRefetch = jest.fn();
    const dialog = (
      <LeaveProjectController
        projectID="proj-1"
        handleClose={handleClose}
        getOwnerProjectsRefetch={getOwnerProjectsRefetch}
        projectsJoinedRefetch={projectsJoinedRefetch}
        getUserWithProjectsRefetch={getUserWithProjectsRefetch}
        onLeaveSuccess={onLeaveSuccess}
      />
    );
    renderWithContext(dialog);

    await act(async () => {
      fireEvent.click(screen.getByText('confirm'));
    });
    expect(mockLeaveProjectMutate).toHaveBeenCalledWith({ body: { projectID: 'proj-1', userID: 'owner-a' } });

    const [, options] = jest.mocked(auth.useLeaveProjectMutation).mock.lastCall;
    options?.onSuccess?.({ message: 'successful' }, { body: { projectID: 'proj-1', userID: 'owner-a' } }, undefined);

    expect(mockShowSuccess).toHaveBeenCalledWith('leaveProjectSuccess');
    expect(localStorage.getItem('projectID')).toBe('');
    expect(localStorage.getItem('projectRole')).toBe('');
    expect(mockUpdateAppStore).toHaveBeenCalledWith({ projectID: '', projectName: '', projectRole: '' });
    expect(getOwnerProjectsRefetch).toHaveBeenCalled();
    expect(projectsJoinedRefetch).toHaveBeenCalled();
    expect(getUserWithProjectsRefetch).toHaveBeenCalled();
    expect(handleClose).toHaveBeenCalled();
    expect(onLeaveSuccess).toHaveBeenCalled();
  });
});
