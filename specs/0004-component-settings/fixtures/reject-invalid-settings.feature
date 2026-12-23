Feature: Reject invalid settings
  A mistake in the settings of a component is rejected when the Application
  is applied, with a message that names the mistake, and nothing is created.

  @wip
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

    Examples:
      | case                     | setting                                                       | message |
      | value and source         | env: [{ name: A, value: b, from: { secret: s, key: k } }]     | from    |
      | neither value nor source | env: [{ name: A }]                                            | from    |
      | Secret and ConfigMap     | env: [{ name: A, from: { secret: s, configMap: c, key: k } }] | secret  |
      | neither of them          | env: [{ name: A, from: { key: k } }]                          | secret  |
      | Secret without a key     | env: [{ name: A, from: { secret: s } }]                       | key     |
      | probe without a check    | probes: { readiness: { period: 5s } }                         | check   |
      | probe with two checks    | probes: { liveness: { tcp: { port: 80 }, command: [ls] } }    | check   |
      | probe port out of range  | probes: { readiness: { tcp: { port: 0 } } }                   | port    |
      | period of zero           | probes: { readiness: { tcp: { port: 80 }, period: 0s } }      | period  |
      | period without a unit    | probes: { readiness: { tcp: { port: 80 }, period: 20 } }      | period  |
      | part of a second         | probes: { readiness: { tcp: { port: 80 }, timeout: 500ms } }  | timeout |
      | unreadable quantity      | resources: { memory: { limit: lots } }                        | memory  |
      | unknown resource         | resources: { disk: { limit: 1Gi } }                           | disk    |
      | request above its limit  | resources: { cpu: { request: "2", limit: "1" } }              | cpu     |
