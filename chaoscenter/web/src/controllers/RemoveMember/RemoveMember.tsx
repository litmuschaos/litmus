import React from 'react';
import { useToaster } from '@harnessio/uicore';
import type { QueryObserverResult, RefetchOptions, RefetchQueryFilters } from '@tanstack/react-query';
import { GetProjectMembersOkResponse, useRemoveInvitationMutation } from '@api/auth';
import { useStrings } from '@strings';
import { getAuthErrorMessage } from '@utils';
import RemoveMemberView from '@views/RemoveMember';

interface RemoveMemberControllerProps {
  userID: string;
  username: string;
  hideDeleteModal: () => void;
  getMembersRefetch: <TPageData>(
    options?: (RefetchOptions & RefetchQueryFilters<TPageData>) | undefined
  ) => Promise<QueryObserverResult<GetProjectMembersOkResponse, unknown>>;
}
export default function RemoveMemberController(props: RemoveMemberControllerProps): React.ReactElement {
  const { userID, username, hideDeleteModal, getMembersRefetch } = props;
  const { showSuccess, showError } = useToaster();
  const { getString } = useStrings();

  const { mutate: removeMemberMutation } = useRemoveInvitationMutation(
    {},
    {
      onSuccess: data => {
        getMembersRefetch();
        showSuccess(data.message);
      },
      onError: err => {
        showError(getAuthErrorMessage(err, getString('noData.message')));
        getMembersRefetch();
        hideDeleteModal();
      }
    }
  );

  return (
    <RemoveMemberView
      {...props}
      removeMemberMutation={removeMemberMutation}
      userID={userID}
      username={username}
      handleClose={hideDeleteModal}
    />
  );
}
