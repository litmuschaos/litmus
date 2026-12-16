/* eslint-disable */
import { useMutation, UseMutationOptions } from '@tanstack/react-query';

import { fetcher, FetcherOptions } from 'services/fetcher';

export type UpdateMemberRoleRequestBody = {
  projectID: string;
  role: 'Executor' | 'Owner' | 'Viewer' | 'Editor';
  userID: string;
};

export type UpdateMemberRoleOkResponse = {
  message?: string;
};

export type UpdateMemberRoleErrorResponse = unknown;

export interface UpdateMemberRoleProps extends Omit<FetcherOptions<unknown, UpdateMemberRoleRequestBody>, 'url'> {
  body: UpdateMemberRoleRequestBody;
}

export function updateMemberRole(props: UpdateMemberRoleProps): Promise<UpdateMemberRoleOkResponse> {
  return fetcher<UpdateMemberRoleOkResponse, unknown, UpdateMemberRoleRequestBody>({
    url: `/auth/update_member_role`,
    method: 'POST',
    ...props
  });
}

export type UpdateMemberRoleMutationProps<T extends keyof UpdateMemberRoleProps> = Omit<UpdateMemberRoleProps, T> &
  Partial<Pick<UpdateMemberRoleProps, T>>;

/**
 * This API is used to update a member role in a project
 */
export function useUpdateMemberRoleMutation<T extends keyof UpdateMemberRoleProps>(
  props: Pick<Partial<UpdateMemberRoleProps>, T>,
  options?: Omit<
    UseMutationOptions<UpdateMemberRoleOkResponse, UpdateMemberRoleErrorResponse, UpdateMemberRoleMutationProps<T>>,
    'mutationKey' | 'mutationFn'
  >
) {
  return useMutation<UpdateMemberRoleOkResponse, UpdateMemberRoleErrorResponse, UpdateMemberRoleMutationProps<T>>(
    (mutateProps: UpdateMemberRoleMutationProps<T>) =>
      updateMemberRole({ ...props, ...mutateProps } as UpdateMemberRoleProps),
    options
  );
}
