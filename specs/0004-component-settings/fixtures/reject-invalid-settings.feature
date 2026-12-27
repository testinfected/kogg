Feature: Reject invalid settings
  A mistake in the settings of a component is rejected when the Application
  is applied, with a message that names the mistake, and nothing is created.

  Scenario Outline: An invalid setting is rejected
    When the application developer applies the Application:
      """yaml
      apiVersion: kogg.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: web
            type: stateless
            properties:
              image: nginx:1.27
              <setting>
      """
    Then the Application is rejected with a message containing "<message>"
    And there are no Deployments

    Examples: Environment
      | case                     | setting                                                       | message                        |
      | value and source         | env: [{ name: A, value: b, from: { secret: s, key: k } }]     | either a value or from         |
      | neither value nor source | env: [{ name: A }]                                            | either a value or from         |
      | Secret and ConfigMap     | env: [{ name: A, from: { secret: s, configMap: c, key: k } }] | either a secret or a configMap |
      | neither of them          | env: [{ name: A, from: { key: k } }]                          | either a secret or a configMap |
      | Secret without a key     | env: [{ name: A, from: { secret: s } }]                       | key: Required value            |

    Examples: Probes
      | case                    | setting                                                     | message                    |
      | probe without a check   | probes: { readiness: {} }                                   | exactly one check          |
      | probe with two checks   | probes: { readiness: { tcp: { port: 80 }, command: [ls] } } | exactly one check          |
      | probe port out of range | probes: { readiness: { tcp: { port: 0 } } }                 | greater than or equal to 1 |

    Examples: Timing
      | case                  | setting                                                      | message                            |
      | period of zero        | probes: { readiness: { tcp: { port: 80 }, period: 0s } }     | whole seconds, at least 1s         |
      | period without a unit | probes: { readiness: { tcp: { port: 80 }, period: 20 } }     | properties.probes.readiness.period |
      | part of a second      | probes: { readiness: { tcp: { port: 80 }, timeout: 500ms } } | whole seconds, at least 1s         |

    @wip
    Examples: Resources
      | case                    | setting                                          | message                                 |
      | unreadable quantity     | resources: { memory: { limit: lots } }           | memory.limit in body should match       |
      | unknown resource        | resources: { disk: { limit: 1Gi } }              | properties.resources.disk               |
      | request above its limit | resources: { cpu: { request: "2", limit: "1" } } | the request must not be above the limit |
