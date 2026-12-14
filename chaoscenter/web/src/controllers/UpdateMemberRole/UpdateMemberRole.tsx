import React from 'react';
import { useToaster } from '@harnessio/uicore';
import type { QueryObserverResult, RefetchOptions, RefetchQueryFilters } from '@tanstack/react-query';
import { useHistory, useParams } from 'react-router-dom';
import { GetProjectMembersOkResponse, ProjectMember, useUpdateMemberRoleMutation } from '@api/auth';
import { useAppStore } from '@context';
import { useRouteWithBaseUrl } from '@hooks';
import { PermissionGroup } from '@models';
import { useStrings } from '@strings';
import { getAuthErrorMessage, setUserDetails } from '@utils';
import UpdateMemberRoleView from '@views/UpdateMemberRole';

export interface UpdateMemberRoleControllerProps {
  userID: string;
  username: string;
  currentRole: ProjectMember['role'];
  handleClose: () => void;
  getMembersRefetch: <TPageData>(
    options?: (RefetchOptions & RefetchQueryFilters<TPageData>) | undefined
  ) => Promise<QueryObserverResult<GetProjectMembersOkResponse, unknown>>;
}

export default function UpdateMemberRoleController(props: UpdateMemberRoleControllerProps): React.ReactElement {
  const { userID, username, currentRole, handleClose, getMembersRefetch } = props;
  const { projectID } = useParams<{ projectID: string }>();
  const history = useHistory();
  const paths = useRouteWithBaseUrl();
  const { currentUserInfo, updateAppStore } = useAppStore();
  const { showSuccess, showError } = useToaster();
  const { getString } = useStrings();

  const { mutate: updateMemberRoleMutation, isLoading } = useUpdateMemberRoleMutation(
    {},
    {
      onSuccess: (_data, variables) => {
        const updatedRole = variables.body.role;
        showSuccess(getString('memberRoleUpdatedSuccess'));
        handleClose();

        if (userID === currentUserInfo?.ID) {
          setUserDetails({ projectRole: updatedRole });
          updateAppStore({ projectRole: updatedRole });
          if (updatedRole !== PermissionGroup.OWNER) {
            history.replace(paths.toDashboard());
            return;
          }
        }

        getMembersRefetch();
      },
      onError: err => {
        showError(getAuthErrorMessage(err, getString('noData.message')));
        getMembersRefetch();
        handleClose();
      }
    }
  );

  return (
    <UpdateMemberRoleView
      projectID={projectID}
      userID={userID}
      username={username}
      currentRole={currentRole}
      updateMemberRoleMutation={updateMemberRoleMutation}
      updateMemberRoleLoading={isLoading}
      handleClose={handleClose}
    />
  );
}
