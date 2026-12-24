import { parse, stringify } from 'yaml';
import { KubernetesYamlService } from '../KubernetesYamlService';

// In-memory stand-in for the IndexedDB experiment store.
let mockExperiment: any;
jest.mock('@db', () => ({
  ChaosObjectStoreNameMap: { EXPERIMENTS: 'experiments' },
  ChaosIDB: class {
    get db() {
      const store = {
        get: async () => mockExperiment,
        put: async (value: any) => {
          mockExperiment = value;
        }
      };
      return Promise.resolve({ transaction: () => ({ objectStore: () => store, done: Promise.resolve() }) });
    }
    handleIDBFailure() {
      throw new Error('IndexedDB failure');
    }
  }
}));
jest.mock('@utils', () => jest.requireActual('utils/yamlUtils'));

const service = new KubernetesYamlService();
const experimentWithEngine = (engine: object, spec: object = {}): any => ({
  name: 'x',
  manifest: {
    kind: 'Workflow',
    metadata: { name: 'x' },
    spec: {
      ...spec,
      entrypoint: 'main',
      templates: [
        { name: 'main', steps: [] },
        { name: 'f', inputs: { artifacts: [{ name: 'f', raw: { data: stringify(engine) } }] } }
      ]
    }
  }
});
const storedEngine = (): any => parse(mockExperiment.manifest.spec.templates[1].inputs.artifacts[0].raw.data);

describe('KubernetesYamlService.updateToleration', () => {
  const toleration = (value: string) => ({ key: 'dedicated', value, operator: 'Equal', effect: 'NoSchedule' });
  const handWritten = { key: 'gpu', operator: 'Exists', effect: 'NoSchedule' };

  test('repeated edits replace the previous entry and keep hand-written ones', async () => {
    mockExperiment = experimentWithEngine({
      kind: 'ChaosEngine',
      spec: { experiments: [{ name: 'f', spec: { components: { tolerations: [handWritten] } } }] }
    });

    for (const value of ['c', 'ch', 'chaos']) await service.updateToleration('k', toleration(value), false);

    expect(storedEngine().spec.experiments[0].spec.components.tolerations).toEqual([handWritten, toleration('chaos')]);
    expect(storedEngine().spec.components.runner.tolerations).toEqual([toleration('chaos')]);
  });
});
