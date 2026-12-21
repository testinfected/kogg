Feature: Report the latest change
  The status says which generation of the Application it describes, so the
  application developer knows whether it takes their latest change into
  account. The Application is reconciling until the change has rolled out.

  Scenario: The status describes the latest change once Kogg acted on it
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      | replicas |
      | web  | stateless | nginx:1.27 | 2        |
    Then the status of the Application "shop" describes its latest generation
    And the Application "shop" is ready
    And the Application "shop" is not reconciling
    And the Deployments are:
      | name | image      | replicas |
      | web  | nginx:1.27 | 2        |

  Scenario: A change that can't roll out keeps the Application reconciling
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    And the Application "shop" is ready
    When the application developer applies the Application "shop" with the components:
      | name | type      | image                      |
      | web  | stateless | registry.invalid/web:0.0.0 |
    Then the Application "shop" is reconciling, with the reason "Progressing" and a message containing "1 old replica left"
    And the Application "shop" is not ready, with the reason "ComponentsNotReady" and a message containing "web"
    And the components of the Application "shop" are:
      | name | ready | message               |
      | web  | false | 0 of 1 replicas ready |
