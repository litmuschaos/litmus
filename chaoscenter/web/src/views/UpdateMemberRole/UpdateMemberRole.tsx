import React from 'react';
import { Button, ButtonVariation, DropDown, Layout, SelectOption, Text } from '@harnessio/uicore';
import { FontVariation } from '@harnessio/design-system';
import { Icon } from '@harnessio/icons';
import type { UseMutateFunction } from '@tanstack/react-query';
import type { ProjectMember, UpdateMemberRoleMutationProps, UpdateMemberRoleOkResponse } from '@api/auth';
import { PermissionGroup } from '@models';
import { useStrings } from '@strings';

export interface UpdateMemberRoleViewProps {
  projectID: string;
  userID: string;
  username: string;
  currentRole: ProjectMember['role'];
  updateMemberRoleMutation: UseMutateFunction<
    UpdateMemberRoleOkResponse,
    unknown,
    UpdateMemberRoleMutationProps<never>,
    unknown
  >;
  updateMemberRoleLoading: boolean;
  handleClose: () => void;
}

export default function UpdateMemberRoleView(props: UpdateMemberRoleViewProps): React.ReactElement {
  const { projectID, userID, username, currentRole, updateMemberRoleMutation, updateMemberRoleLoading, handleClose } =
    props;
  const { getString } = useStrings();
  const [selectedRole, setSelectedRole] = React.useState<ProjectMember['role']>(currentRole);

  const roleOptions: SelectOption[] = [
    { label: getString('owner'), value: PermissionGroup.OWNER },
    { label: getString('Editor'), value: PermissionGroup.EDITOR },
    { label: getString('Executor'), value: PermissionGroup.Executor },
    { label: getString('viewer'), value: PermissionGroup.VIEWER }
  ];

  return (
    <Layout.Vertical padding="medium" style={{ gap: '1rem' }}>
      <Layout.Horizontal flex={{ alignItems: 'center', justifyContent: 'space-between' }}>
        <Text font={{ variation: FontVariation.H4 }}>{getString('editRole')}</Text>
        <Icon name="cross" style={{ cursor: 'pointer' }} size={18} onClick={() => handleClose()} />
      </Layout.Horizontal>
      <Text font={{ variation: FontVariation.BODY }}>{getString('editRoleDescription', { username })}</Text>
      <DropDown
        value={selectedRole}
        items={roleOptions}
        onChange={option => setSelectedRole(option.value as ProjectMember['role'])}
      />
      <Layout.Horizontal style={{ gap: '1rem' }}>
        <Button
          type="submit"
          variation={ButtonVariation.PRIMARY}
          text={getString('confirm')}
          loading={updateMemberRoleLoading}
          disabled={selectedRole === currentRole || updateMemberRoleLoading}
          onClick={() =>
            updateMemberRoleMutation({
              body: {
                projectID,
                userID,
                role: selectedRole
              }
            })
          }
        />
        <Button variation={ButtonVariation.TERTIARY} text={getString('cancel')} onClick={() => handleClose()} />
      </Layout.Horizontal>
    </Layout.Vertical>
  );
}
