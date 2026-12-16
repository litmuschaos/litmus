import React from 'react';
import { useToaster } from '@harnessio/uicore';
import { useHistory, useParams } from 'react-router-dom';
import { ProjectMember, UpdateMemberRoleProps, useUpdateMemberRoleMutation } from '@api/auth';
import { useAppStore } from '@context';
import { useRouteWithBaseUrl } from '@hooks';
import { PermissionGroup } from '@models';
import { useStrings } from '@strings';
import { getAuthErrorMessage, setUserDetails } from '@utils';
import { UpdateMemberRoleView } from '@views/UpdateMemberRole';

export interface UpdateMemberRoleControllerProps {
  userID: string;
  username: string;
  currentRole: ProjectMember['role'];
  handleClose: () => void;
  getMembersRefetch: () => void;
}

export const UpdateMemberRoleController = (props: UpdateMemberRoleControllerProps): React.ReactElement => {
  const { userID, username, currentRole, handleClose, getMembersRefetch } = props;
  const { projectID } = useParams<{ projectID: string }>();
  const history = useHistory();
  const paths = useRouteWithBaseUrl();
  const { currentUserInfo, updateAppStore } = useAppStore();
  const { showSuccess, showError } = useToaster();
  const { getString } = useStrings();

  const onError = (err: unknown): void => {
    showError(getAuthErrorMessage(err, getString('noData.message')));
    getMembersRefetch();
    handleClose();
  };

  const onSuccess = (_data: unknown, { body }: UpdateMemberRoleProps): void => {
    showSuccess(getString('memberRoleUpdatedSuccess'));
    handleClose();

    if (userID === currentUserInfo?.ID) {
      setUserDetails({ projectRole: body.role });
      updateAppStore({ projectRole: body.role });
      if (body.role !== PermissionGroup.OWNER) {
        history.replace(paths.toDashboard());
        return;
      }
    }
    getMembersRefetch();
  };

  const { mutate, isLoading } = useUpdateMemberRoleMutation<never>({}, { onError, onSuccess });

  return (
    <UpdateMemberRoleView
      projectID={projectID}
      userID={userID}
      username={username}
      currentRole={currentRole}
      updateMemberRoleMutation={mutate}
      updateMemberRoleLoading={isLoading}
      handleClose={handleClose}
    />
  );
};
