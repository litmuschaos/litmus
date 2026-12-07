import React from 'react';
import '@testing-library/jest-dom';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { Route } from 'react-router-dom';
import { VisualYamlSelectedView } from '@harnessio/uicore';
import type { FormikProps } from 'formik';
import { ChaosObjectStoreNameMap, ExperimentMetadata } from '@db';
import { InfrastructureType } from '@api/entities';
import experimentYamlService from '@services/experiment';
import { TestWrapper } from 'utils/testUtils';
import StudioActionButtons from '@views/ChaosStudio/StudioActionButtons';
import StudioOverviewView from '../StudioOverview';

jest.mock('@controllers/KubernetesChaosInfrastructureReferenceField', () => ({
  __esModule: true,
  default: () => null
}));

jest.mock('@hooks', () => ({
  ...jest.requireActual('@hooks'),
  useImageRegistry: () => ({ imageRegistry: { repo: 'litmuschaos', secret: '' }, loading: false })
}));

beforeEach(() => {
  window.localStorage.setItem('litmus-theme', 'light');
});

describe('StudioOverview change tracking', () => {
  const handler = experimentYamlService.getInfrastructureTypeHandler(InfrastructureType.KUBERNETES)!;
  const savedExperiment: ExperimentMetadata = {
    id: 'experiment-1',
    name: 'pod-delete',
    chaosInfrastructure: { id: 'infra-1' },
    imageRegistry: { repo: 'litmuschaos', secret: '' },
    unsavedChanges: false
  };

  async function renderOverview(experiment = savedExperiment): Promise<void> {
    await (await handler.db).put(ChaosObjectStoreNameMap.EXPERIMENTS, experiment, 'experiment-1');
    window.history.pushState({}, '', `/studio/experiment-1?tab=OVERVIEW&unsavedChanges=${!!experiment.unsavedChanges}`);
    render(
      <TestWrapper>
        <Route path="/studio/:experimentKey">
          <StudioOverviewView
            formRef={React.createRef() as React.MutableRefObject<FormikProps<ExperimentMetadata> | undefined>}
            openDiscardDialog={jest.fn()}
            setError={jest.fn()}
            disabledExperimentTypeSwitching
            setViewFilter={jest.fn<void, [VisualYamlSelectedView]>()}
          />
          <StudioActionButtons
            disabled={false}
            loading={false}
            handleDiscard={jest.fn()}
            saveExperimentHandler={jest.fn()}
            runExperimentHandler={jest.fn()}
          />
        </Route>
      </TestWrapper>
    );
    await screen.findByDisplayValue('pod-delete');
  }

  async function submitOverview(): Promise<void> {
    fireEvent.click(screen.getByRole('button', { name: 'next' }));
    await waitFor(() => expect(new URLSearchParams(window.location.search).get('tab')).toBe('BUILDER'));
  }

  test('keeps Save disabled when continuing without edits, including empty optional fields', async () => {
    await renderOverview();
    await submitOverview();
    expect(screen.getByRole('button', { name: 'save' })).toBeDisabled();
    expect((await handler.getExperiment('experiment-1'))?.unsavedChanges).toBe(false);
  });

  test('keeps Save disabled when a name edit is reverted before continuing', async () => {
    await renderOverview();
    const name = screen.getByDisplayValue('pod-delete');
    fireEvent.change(name, { target: { value: 'pod-delete-edited' } });
    fireEvent.change(name, { target: { value: 'pod-delete' } });
    await submitOverview();
    expect(screen.getByRole('button', { name: 'save' })).toBeDisabled();
  });

  test('enables Save and stores an actual edit', async () => {
    await renderOverview();
    fireEvent.change(screen.getByDisplayValue('pod-delete'), { target: { value: 'pod-delete-edited' } });
    await submitOverview();
    expect(screen.getByRole('button', { name: 'save' })).toBeEnabled();
    expect(await handler.getExperiment('experiment-1')).toMatchObject({
      name: 'pod-delete-edited',
      unsavedChanges: true
    });
  });

  test('preserves changes already made in the builder', async () => {
    await renderOverview({ ...savedExperiment, unsavedChanges: true });
    await submitOverview();
    expect(screen.getByRole('button', { name: 'save' })).toBeEnabled();
    expect((await handler.getExperiment('experiment-1'))?.unsavedChanges).toBe(true);
  });
});
