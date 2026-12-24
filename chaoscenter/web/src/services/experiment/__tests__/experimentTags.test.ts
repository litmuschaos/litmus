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

describe('KubernetesYamlService.updateExperimentDetails', () => {
  test.each([[['nightly']], [[]]])('replaces the stored tags with %j', async tags => {
    mockExperiment = { name: 'x', tags: ['prod', 'nightly'], chaosInfrastructure: { id: 'a', namespace: 'litmus' } };

    await service.updateExperimentDetails('k', { name: 'x', tags, chaosInfrastructure: { id: 'b' } });

    expect(mockExperiment.tags).toEqual(tags);
    expect(mockExperiment.chaosInfrastructure).toEqual({ id: 'b', namespace: 'litmus' });
  });
});
