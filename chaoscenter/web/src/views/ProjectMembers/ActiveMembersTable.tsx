import { Button, ButtonVariation, Dialog, Layout, Popover, TableV2, Text, useToggleOpen } from '@harnessio/uicore';
import React, { useMemo } from 'react';
import type { Column, Row } from 'react-table';
import type { QueryObserverResult, RefetchOptions, RefetchQueryFilters } from '@tanstack/react-query';
import { Classes, Menu, PopoverInteractionKind, Position } from '@blueprintjs/core';
import { Color, FontVariation } from '@harnessio/design-system';
import { Icon, IconName } from '@harnessio/icons';
import { useHistory, useParams } from 'react-router-dom';
import { useStrings } from '@strings';
import type { GetProjectMembersOkResponse, ProjectMember } from '@api/auth';
import { useAppStore } from '@context';
import { useRouteWithBaseUrl } from '@hooks';
import { countActiveAcceptedOwners, isActiveAcceptedOwner, killEvent } from '@utils';
import { PermissionGroup } from '@models';
import RbacMenuItem from '@components/RbacMenuItem';
import DarkPopover from '@components/DarkPopover';
import LeaveProjectController from '@controllers/LeaveProject';
import RemoveMemberController from '@controllers/RemoveMember/RemoveMember';
import { UpdateMemberRoleController } from '@controllers/UpdateMemberRole';
import Loader from '@components/Loader';
import { MemberEmail, MemberName, MemberPermission } from './ActiveMembersListColumns';
import css from './ProjectMember.module.scss';

const HOVER_CLOSE_DELAY_MS = 50;

interface DisabledActionMenuItemProps {
  icon: IconName;
  text: string;
  reason: string;
}

const DisabledActionMenuItem = ({ icon, text, reason }: DisabledActionMenuItemProps): React.ReactElement => {
  return (
    <DarkPopover
      openOnTargetFocus={false}
      fill
      usePortal
      hoverCloseDelay={HOVER_CLOSE_DELAY_MS}
      interactionKind={PopoverInteractionKind.HOVER}
      content={
        <Layout.Vertical padding="small" style={{ maxWidth: 260 }}>
          <Text font={{ variation: FontVariation.SMALL }} color={Color.WHITE}>
            {reason}
          </Text>
        </Layout.Vertical>
      }
    >
      <div onClick={event => event.stopPropagation()}>
        <Menu.Item icon={<Icon name={icon} />} text={text} disabled />
      </div>
    </DarkPopover>
  );
};

interface ActiveMembersTableViewProps {
  activeMembers: ProjectMember[] | undefined;
  isLoading: boolean;
  getMembersRefetch: <TPageData>(
    options?: (RefetchOptions & RefetchQueryFilters<TPageData>) | undefined
  ) => Promise<QueryObserverResult<GetProjectMembersOkResponse, unknown>>;
}
export default function ActiveMembersTableView({
  activeMembers,
  getMembersRefetch,
  isLoading
}: ActiveMembersTableViewProps): React.ReactElement {
  const { getString } = useStrings();
  const { currentUserInfo } = useAppStore();
  const { projectID } = useParams<{ projectID: string }>();
  const history = useHistory();
  const accountScopedPaths = useRouteWithBaseUrl('account');
  const activeOwnerCount = useMemo(() => countActiveAcceptedOwners(activeMembers), [activeMembers]);

  const envColumns = useMemo<Column<ProjectMember>[]>(() => {
    return [
      {
        Header: getString('members').toUpperCase(),
        id: 'username',
        width: '40%',
        accessor: 'username',
        Cell: MemberName
      },
      {
        Header: getString('email').toUpperCase(),
        id: 'email',
        accessor: 'email',
        width: '30%',
        Cell: MemberEmail
      },
      {
        Header: getString('permissions').toUpperCase(),
        id: 'role',
        accessor: 'role',
        width: '30%',
        Cell: MemberPermission
      },
      {
        Header: '',
        id: 'threeDotMenu',
        disableSortBy: true,
        Cell: ({ row: { original: data } }: { row: Row<ProjectMember> }) => {
          const { open: openDeleteModal, isOpen: isDeleteModalOpen, close: hideDeleteModal } = useToggleOpen();
          const { open: openEditModal, isOpen: isEditModalOpen, close: hideEditModal } = useToggleOpen();
          const { open: openLeaveModal, isOpen: isLeaveModalOpen, close: hideLeaveModal } = useToggleOpen();

          const isSelf = data.userID === currentUserInfo?.ID;
          const isLastOwner = isActiveAcceptedOwner(data) && activeOwnerCount <= 1;

          return (
            <Layout.Vertical flex={{ justifyContent: 'center', alignItems: 'flex-end' }} onClick={killEvent}>
              <Popover className={Classes.DARK} position={Position.LEFT} interactionKind={PopoverInteractionKind.HOVER}>
                <Button variation={ButtonVariation.ICON} icon="Options" />
                <Menu style={{ backgroundColor: 'unset' }}>
                  {isLastOwner ? (
                    <DisabledActionMenuItem
                      icon="edit"
                      text={getString('editRole')}
                      reason={getString('lastOwnerRestriction')}
                    />
                  ) : (
                    <RbacMenuItem
                      icon="edit"
                      text={getString('editRole')}
                      onClick={openEditModal}
                      permission={PermissionGroup.OWNER}
                    />
                  )}
                  {isSelf ? (
                    isLastOwner ? (
                      <DisabledActionMenuItem
                        icon="log-out"
                        text={getString('leaveProject')}
                        reason={getString('lastOwnerRestriction')}
                      />
                    ) : (
                      <Menu.Item
                        icon={<Icon name="log-out" />}
                        text={getString('leaveProject')}
                        onClick={openLeaveModal}
                      />
                    )
                  ) : isLastOwner ? (
                    <DisabledActionMenuItem
                      icon="trash"
                      text={getString('removeMember')}
                      reason={getString('lastOwnerRestriction')}
                    />
                  ) : (
                    <RbacMenuItem
                      icon="trash"
                      text={getString('removeMember')}
                      onClick={openDeleteModal}
                      permission={PermissionGroup.OWNER}
                    />
                  )}
                </Menu>
              </Popover>
              {isEditModalOpen && (
                <Dialog
                  isOpen={isEditModalOpen}
                  canOutsideClickClose={false}
                  canEscapeKeyClose={false}
                  onClose={() => hideEditModal()}
                  className={css.nameChangeDialog}
                >
                  <UpdateMemberRoleController
                    userID={data.userID}
                    username={data.username}
                    currentRole={data.role}
                    handleClose={hideEditModal}
                    getMembersRefetch={getMembersRefetch}
                  />
                </Dialog>
              )}
              {isLeaveModalOpen && (
                <Dialog
                  isOpen={isLeaveModalOpen}
                  canOutsideClickClose={false}
                  canEscapeKeyClose={false}
                  onClose={() => hideLeaveModal()}
                  className={css.nameChangeDialog}
                >
                  <LeaveProjectController
                    handleClose={hideLeaveModal}
                    projectID={projectID}
                    getMembersRefetch={getMembersRefetch}
                    onLeaveSuccess={() => history.replace(accountScopedPaths.toProjects())}
                  />
                </Dialog>
              )}
              {isDeleteModalOpen && (
                <Dialog
                  isOpen={isDeleteModalOpen}
                  canOutsideClickClose={false}
                  canEscapeKeyClose={false}
                  onClose={() => hideDeleteModal()}
                  className={css.nameChangeDialog}
                >
                  <RemoveMemberController
                    userID={data.userID}
                    username={data.username}
                    hideDeleteModal={hideDeleteModal}
                    getMembersRefetch={getMembersRefetch}
                  />
                </Dialog>
              )}
            </Layout.Vertical>
          );
        }
      }
    ];
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accountScopedPaths, activeOwnerCount, currentUserInfo?.ID, getMembersRefetch, history, projectID]);
  return (
    <Layout.Vertical height={'100%'} padding="medium">
      <Text font={{ variation: FontVariation.H6 }}>
        {getString('totalMembers')}: {activeMembers?.length ?? 0}
      </Text>
      <Loader
        loading={isLoading}
        noData={{
          when: () => activeMembers?.length === 0,
          messageTitle: getString('membersNotAvailableTitle'),
          message: getString('membersNotAvailableMessage')
        }}
      >
        {activeMembers && <TableV2<ProjectMember> columns={envColumns} sortable data={activeMembers} />}
      </Loader>
    </Layout.Vertical>
  );
}
