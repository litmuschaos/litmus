import React from 'react';
import '@testing-library/jest-dom';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { Route } from 'react-router-dom';

import { TestWrapper } from 'utils/testUtils';
import { StudioMode } from '@models';
import { ChaosObjectStoreNameMap, Experiment } from '@db';
import { InfrastructureType } from '@api/entities';
import experimentYamlService from '@services/experiment';
import ChaosStudioView from './ChaosStudio';

jest.mock('@components/MainNav', () => ({
  __esModule: true,
  default: function MockMainNav() {
    return null;
  }
}));

jest.mock('@components/SideNav', () => ({
  __esModule: true,
  default: function MockSideNav() {
    return null;
  }
}));

jest.mock('@components/LitmusBreadCrumbs', () => ({
  __esModule: true,
  default: function MockLitmusBreadCrumbs() {
    return null;
  }
}));

jest.mock('@views/StudioOverview', () => ({
  __esModule: true,
  default: function MockStudioOverviewView() {
    return <div>overview</div>;
  }
}));

jest.mock('@views/StudioSchedule', () => ({
  __esModule: true,
  default: function MockStudioScheduleView() {
    return <div>schedule</div>;
  }
}));

jest.mock('@views/ExperimentYAMLBuilder', () => ({
  __esModule: true,
  default: function MockExperimentYamlBuilderView() {
    return <div>yaml-builder</div>;
  }
}));

jest.mock('@views/ExperimentVisualBuilder/ExperimentVisualBuilder', () => ({
  __esModule: true,
  default: function MockExperimentVisualBuilderView() {
    return <div>visual-builder</div>;
  }
}));

jest.mock('@errors', () => ({
  __esModule: true,
  ParentComponentErrorWrapper: function MockParentComponentErrorWrapper(props: { children: React.ReactNode }) {
    return <>{props.children}</>;
  }
}));

jest.mock('./StudioActionButtons', () => ({
  __esModule: true,
  default: function MockStudioActionButtons(props: {
    runExperimentHandler: () => void;
    saveExperimentHandler: () => Promise<void>;
  }) {
    return (
      <>
        <button type="button" onClick={props.runExperimentHandler}>
          run
        </button>
        <button type="button" onClick={props.saveExperimentHandler}>
          save
        </button>
      </>
    );
  }
}));

jest.mock('@harnessio/uicore', () => {
  const actual = jest.requireActual('@harnessio/uicore');
  return {
    ...actual,
    useToaster: () => ({
      showError: jest.fn(),
      showSuccess: jest.fn(),
      showWarning: jest.fn()
    })
  };
});

beforeEach(() => {
  window.localStorage.setItem('litmus-theme', 'light');
});

describe('ChaosStudioView', () => {
  const handler = experimentYamlService.getInfrastructureTypeHandler(InfrastructureType.KUBERNETES)!;
  const experiment: Experiment = {
    name: 'pod-delete',
    chaosInfrastructure: { id: 'infra-1' },
    unsavedChanges: true,
    manifest: {
      apiVersion: 'argoproj.io/v1alpha1',
      kind: 'Workflow',
      metadata: { name: 'pod-delete' },
      spec: {
        entrypoint: 'chaos',
        templates: [
          { name: 'chaos', steps: [] },
          { name: 'install-chaos-faults', inputs: { artifacts: [{ name: 'pod-delete' }] } },
          { name: 'cleanup-chaos-resources', container: { name: 'cleanup', args: ['original cleanup command'] } }
        ]
      }
    }
  };

  async function renderForSave(): Promise<jest.Mock> {
    await (await handler.db).put(ChaosObjectStoreNameMap.EXPERIMENTS, experiment, 'exp-1');
    window.history.pushState({}, '', '/studio/exp-1?tab=BUILDER&infrastructureType=Kubernetes&unsavedChanges=true');
    const saveMutation = jest.fn();
    render(
      <TestWrapper>
        <Route path="/studio/:experimentKey">
          <ChaosStudioView
            saveChaosExperimentMutation={saveMutation}
            runChaosExperimentMutation={jest.fn()}
            loading={{ saveChaosExperiment: false, runChaosExperiment: false }}
            mode={StudioMode.EDIT}
          />
        </Route>
      </TestWrapper>
    );
    await waitFor(() =>
      expect(screen.getByRole('tab', { name: /schedule/ })).not.toHaveAttribute('aria-disabled', 'true')
    );
    fireEvent.click(screen.getByRole('button', { name: 'save' }));
    await waitFor(() => expect(saveMutation).toHaveBeenCalledTimes(1));
    return saveMutation;
  }

  test('keeps a successfully saved experiment clean when switching tabs', async () => {
    const saveMutation = await renderForSave();
    await act(async () => saveMutation.mock.calls[0][0].onCompleted());
    expect((await handler.getExperiment('exp-1'))?.unsavedChanges).toBe(false);
    fireEvent.click(screen.getByRole('tab', { name: /schedule/ }));
    await waitFor(() => expect(new URLSearchParams(window.location.search).get('tab')).toBe('SCHEDULE'));
    expect(new URLSearchParams(window.location.search).get('unsavedChanges')).toBe('false');
  });

  test('preserves edits made while a save request is in flight', async () => {
    const saveMutation = await renderForSave();
    await handler.updateExperimentDetails('exp-1', { name: 'edited-during-save', unsavedChanges: true });
    await act(async () => saveMutation.mock.calls[0][0].onCompleted());
    expect(await handler.getExperiment('exp-1')).toMatchObject({ name: 'edited-during-save', unsavedChanges: true });
    expect(new URLSearchParams(window.location.search).get('unsavedChanges')).toBe('true');
  });

  test('keeps changes unsaved until the server confirms the save', async () => {
    await renderForSave();
    expect((await handler.getExperiment('exp-1'))?.unsavedChanges).toBe(true);
    expect(new URLSearchParams(window.location.search).get('unsavedChanges')).toBe('true');
  });

  test('prevents rapid double-click from running twice (ghost loading regression)', () => {
    window.history.pushState({}, 'Test', '/studio/exp-1?tab=OVERVIEW&unsavedChanges=false');

    const runChaosExperimentMutation = jest.fn();

    render(
      <TestWrapper>
        <Route path="/studio/:experimentKey">
          <ChaosStudioView
            saveChaosExperimentMutation={jest.fn() as never}
            runChaosExperimentMutation={runChaosExperimentMutation as never}
            loading={{ saveChaosExperiment: false, runChaosExperiment: false }}
            mode={StudioMode.EDIT}
          />
        </Route>
      </TestWrapper>
    );

    const runButton = screen.getByRole('button', { name: 'run' });

    fireEvent.click(runButton);
    fireEvent.click(runButton);

    expect(runChaosExperimentMutation).toHaveBeenCalledTimes(1);
  });
});
