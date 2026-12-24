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

describe('KubernetesYamlService advanced tuning removal', () => {
  const components = { nodeSelector: { disk: 'ssd' }, tolerations: [{ key: 'gpu', operator: 'Exists' }] };
  const engine = { kind: 'ChaosEngine', spec: { experiments: [{ name: 'f', spec: { components } }] } };

  test('keeps engine settings when the workflow sets none', async () => {
    mockExperiment = experimentWithEngine(engine);

    await service.updateNodeSelector('k', { key: '', value: '' }, true);
    await service.updateToleration('k', {} as any, true);

    expect(storedEngine().spec.experiments[0].spec.components).toEqual(components);
  });

  test('still removes what was added through the workflow', async () => {
    mockExperiment = experimentWithEngine(engine, {
      nodeSelector: components.nodeSelector,
      tolerations: components.tolerations
    });

    await service.updateNodeSelector('k', { key: '', value: '' }, true);
    await service.updateToleration('k', {} as any, true);

    expect(storedEngine().spec.experiments[0].spec.components).toEqual({});
  });
});
