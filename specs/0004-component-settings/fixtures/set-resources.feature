Feature: Set the CPU and memory of components
  A component says how much CPU and memory it needs, its requests, and how
  much it may use at most, its limits.

  @wip
  Scenario: A container has the requests and the limits of its component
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
              resources:
                cpu:
                  request: 100m
                memory:
                  request: 64Mi
                  limit: 128Mi
      """
    Then the container of the Deployment "web" has the resources:
      |          | cpu  | memory |
      | requests | 100m | 64Mi   |
      | limits   |      | 128Mi  |

  @wip
  Scenario: Removing the resources of a component removes them from its container
    Given the application developer applied the Application:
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
              resources:
                memory:
                  limit: 128Mi
      """
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    Then the container of the Deployment "web" has no requests and no limits
