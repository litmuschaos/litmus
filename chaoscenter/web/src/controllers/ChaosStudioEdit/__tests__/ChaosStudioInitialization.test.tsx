import React from 'react';
import { render, waitFor } from '@testing-library/react';
import { Route } from 'react-router-dom';
import { ChaosObjectStoreNameMap } from '@db';
import { InfrastructureType } from '@api/entities';
import experimentYamlService from '@services/experiment';
import { TestWrapper } from 'utils/testUtils';
import ChaosStudioCloneController from '@controllers/ChaosStudioClone';
import ChaosStudioEditController from '../ChaosStudioEdit';

jest.mock('@views/ChaosStudio', () => ({ __esModule: true, default: () => null }));
jest.mock('@components/RightSideBarV2', () => ({ __esModule: true, default: () => null }));
jest.mock('@hooks', () => ({
  ...jest.requireActual('@hooks'),
  useImageRegistry: () => ({ imageRegistry: undefined, loading: false })
}));
jest.mock('@api/core', () => ({
  ...jest.requireActual('@api/core'),
  listExperiment: jest.fn().mockReturnValue({
    data: {
      listExperiment: {
        experiments: [
          {
            experimentID: 'exp-1',
            name: 'pod-delete',
            experimentType: 'non-cron',
            infra: { infraID: 'infra-1' },
            experimentManifest: JSON.stringify({
              kind: 'Workflow',
              metadata: { name: 'pod-delete' },
              spec: { templates: [] }
            })
          }
        ]
      }
    },
    refetch: jest.fn()
  }),
  saveChaosExperiment: () => [jest.fn(), { loading: false }],
  runChaosExperiment: () => [jest.fn(), { loading: false }]
}));

beforeEach(() => {
  window.localStorage.setItem('litmus-theme', 'light');
});

describe('Chaos Studio initialization', () => {
  const handler = experimentYamlService.getInfrastructureTypeHandler(InfrastructureType.KUBERNETES)!;

  test.each([
    ['editing', ChaosStudioEditController, true, false],
    ['cloning', ChaosStudioCloneController, false, true]
  ] as const)('%s initializes the stored save state', async (_mode, Controller, previousDirty, expectedDirty) => {
    await (
      await handler.db
    ).put(
      ChaosObjectStoreNameMap.EXPERIMENTS,
      {
        name: 'previous-draft',
        chaosInfrastructure: { id: 'infra-1' },
        unsavedChanges: previousDirty
      },
      'exp-1'
    );
    window.history.pushState({}, '', '/studio/exp-1?tab=BUILDER');
    render(
      <TestWrapper>
        <Route path="/studio/:experimentKey">
          <Controller />
        </Route>
      </TestWrapper>
    );
    await waitFor(async () => {
      const experiment = await handler.getExperiment('exp-1');
      expect(experiment?.manifest).toBeDefined();
      expect(experiment?.unsavedChanges).toBe(expectedDirty);
    });
  });
});
