import { KubernetesYamlService } from '../KubernetesYamlService';

jest.mock('@db', () => ({ ChaosIDB: class {} }));
jest.mock('@utils', () => ({ yamlStringify: jest.fn() }));

const service = new KubernetesYamlService();

describe('KubernetesYamlService.updateFaultTunablesInFaultData', () => {
  test('writes env to a ChaosEngine that has no components block', () => {
    const faultData = { faultName: 'f', engineCR: { spec: { experiments: [{ name: 'f', spec: {} }] } } } as any;

    service.updateFaultTunablesInFaultData(faultData, { TOTAL_CHAOS_DURATION: { type: 'Text', value: '60' } } as any);

    expect(faultData.engineCR.spec.experiments[0].spec.components.env).toEqual([
      { name: 'TOTAL_CHAOS_DURATION', value: '60', valueFrom: undefined }
    ]);
  });
});
