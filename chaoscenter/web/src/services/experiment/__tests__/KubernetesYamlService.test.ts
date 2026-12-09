import { KubernetesYamlService } from '../KubernetesYamlService';

describe('KubernetesYamlService.getTemplatesAndSteps', () => {
  const service = new KubernetesYamlService();

  const templates = [{ name: 'main', steps: [[{ name: 'step-1', template: 'fault-1' }]] }, { name: 'fault-1' }];

  test('returns undefined values when manifest is undefined', () => {
    expect(service.getTemplatesAndSteps(undefined)).toEqual([undefined, undefined, undefined]);
  });

  test('reads templates and entrypoint steps from a Workflow', () => {
    const spec = { entrypoint: 'main', templates };
    const [t, s, sp] = service.getTemplatesAndSteps({ kind: 'Workflow', spec } as any);
    expect(t).toBe(templates);
    expect(s).toEqual(templates[0].steps);
    expect(sp).toBe(spec);
  });

  test('reads from spec.workflowSpec for a CronWorkflow', () => {
    const workflowSpec = { entrypoint: 'main', templates };
    const [t, s, sp] = service.getTemplatesAndSteps({ kind: 'CronWorkflow', spec: { workflowSpec } } as any);
    expect(t).toBe(templates);
    expect(s).toEqual(templates[0].steps);
    expect(sp).toBe(workflowSpec);
  });

  test('returns undefined values for an unknown kind', () => {
    expect(service.getTemplatesAndSteps({ kind: 'Other' } as any)).toEqual([undefined, undefined, undefined]);
  });
});
