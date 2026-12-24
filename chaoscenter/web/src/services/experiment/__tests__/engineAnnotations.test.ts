import { stringify } from 'yaml';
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
      return Promise.resolve({
        get: store.get,
        transaction: () => ({ objectStore: () => store, done: Promise.resolve() })
      });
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

describe('KubernetesYamlService.preProcessChaosEngineAndExperimentManifest', () => {
  test('pod annotations keep the runner image pull secret', async () => {
    mockExperiment = experimentWithEngine({}, { podMetadata: { annotations: { team: 'chaos' } } });
    mockExperiment.imageRegistry = { repo: 'registry.example.com', secret: 'regcred' };

    const result = await service.preProcessChaosEngineAndExperimentManifest(
      'k',
      { spec: { experiments: [{ name: 'f', spec: {} }] } } as any,
      { spec: { definition: { env: [] } } } as any
    );

    expect(result?.chaosEngine.spec?.components?.runner).toEqual({
      imagePullSecrets: [{ name: 'regcred' }],
      runnerAnnotation: { team: 'chaos' }
    });
  });
});
