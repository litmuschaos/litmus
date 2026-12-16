import React from 'react';
import { useToaster } from '@harnessio/uicore';
import type { RefetchOptions, RefetchQueryFilters, QueryObserverResult } from '@tanstack/react-query';
import LeaveProjectView from '@views/LeaveProject';
import {
  GetOwnerProjectsOkResponse,
  GetProjectMembersOkResponse,
  GetUserWithProjectOkResponse,
  ListInvitationsOkResponse,
  useLeaveProjectMutation
} from '@api/auth';
import { useAppStore } from '@context';
import { useStrings } from '@strings';
import { getAuthErrorMessage, getUserDetails, setUserDetails } from '@utils';

interface LeaveProjectControllerProps {
  handleClose: () => void;
  projectsJoinedRefetch?: <TPageData>(
    options?: (RefetchOptions & RefetchQueryFilters<TPageData>) | undefined
  ) => Promise<QueryObserverResult<ListInvitationsOkResponse, unknown>>;
  projectID: string | undefined;
  getUserWithProjectsRefetch?: <TPageData>(
    options?: (RefetchOptions & RefetchQueryFilters<TPageData>) | undefined
  ) => Promise<QueryObserverResult<GetUserWithProjectOkResponse, unknown>>;
  getOwnerProjectsRefetch?: <TPageData>(
    options?: (RefetchOptions & RefetchQueryFilters<TPageData>) | undefined
  ) => Promise<QueryObserverResult<GetOwnerProjectsOkResponse, unknown>>;
  getMembersRefetch?: <TPageData>(
    options?: (RefetchOptions & RefetchQueryFilters<TPageData>) | undefined
  ) => Promise<QueryObserverResult<GetProjectMembersOkResponse, unknown>>;
  onLeaveSuccess?: () => void;
}

export default function LeaveProjectController(props: LeaveProjectControllerProps): React.ReactElement {
  const {
    handleClose,
    projectsJoinedRefetch,
    projectID,
    getUserWithProjectsRefetch,
    getOwnerProjectsRefetch,
    getMembersRefetch,
    onLeaveSuccess
  } = props;
  const { projectID: activeProjectID, updateAppStore } = useAppStore();
  const { showSuccess, showError } = useToaster();
  const { getString } = useStrings();

  const { mutate: leaveProjectMutation } = useLeaveProjectMutation(
    {},
    {
      onSuccess: () => {
        showSuccess(getString('leaveProjectSuccess'));

        const currentSelectedProjectID = activeProjectID || getUserDetails().projectID;
        if (projectID && currentSelectedProjectID === projectID) {
          setUserDetails({ projectID: '', projectRole: '' });
          updateAppStore({ projectID: '', projectName: '', projectRole: '' });
        }

        projectsJoinedRefetch?.();
        getUserWithProjectsRefetch?.();
        getOwnerProjectsRefetch?.();
        handleClose();
        onLeaveSuccess?.();
      },
      onError: err => {
        showError(getAuthErrorMessage(err, getString('noData.message')));
        projectsJoinedRefetch?.();
        getOwnerProjectsRefetch?.();
        getMembersRefetch?.();
        handleClose();
      }
    }
  );

  return (
    <LeaveProjectView handleClose={handleClose} leaveProjectMutation={leaveProjectMutation} projectID={projectID} />
  );
}
