Feature: Change the components of an Application
  Applying a changed Application changes what runs on the cluster. The
  components that didn't change are left as they are.

  @wip
  Scenario: Changing a component changes its Deployment and its Service
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.26 | 80   |
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      | replicas | port |
      | web  | stateless | nginx:1.27 | 2        | 8080 |
    Then the Deployments are:
      | name | image      | replicas | owner            |
      | web  | nginx:1.27 | 2        | Application/shop |
    And the Service "web" exposes the ports:
      | name | port | target port | protocol |
      |      | 8080 | 8080        | TCP      |

  @wip
  Scenario: A component added to an Application is deployed
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    When the application developer applies the Application "shop" with the components:
      | name   | type      | image                           |
      | web    | stateless | nginx:1.27                      |
      | mailer | stateless | registry.example.com/mailer:1.4 |
    Then the Deployments are:
      | name   | image                           | owner            |
      | web    | nginx:1.27                      | Application/shop |
      | mailer | registry.example.com/mailer:1.4 | Application/shop |
