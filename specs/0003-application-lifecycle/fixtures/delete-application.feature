Feature: Delete an Application
  Deleting an Application removes everything it controls, and nothing else.

  @wip
  Scenario: Deleting an Application removes its Deployments and Services
    Given the application developer applied the Application "shop" with the components:
      | name   | type      | image      | port |
      | web    | stateless | nginx:1.27 | 80   |
      | mailer | stateless | nginx:1.27 |      |
    And the Application "shop" is ready
    When the application developer deletes the Application "shop"
    Then there are no Deployments
    And there are no Services

  @wip
  Scenario: Deleting an Application can wait for its resources to go
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      | port |
      | web  | stateless | nginx:1.27 | 80   |
    And the Application "shop" is ready
    When the application developer deletes the Application "shop", waiting for its resources to go
    Then the Application "shop" is gone
    And there are no Deployments
    And there are no Services

  @wip
  Scenario: Deleting an Application leaves foreign resources unchanged
    Given the Deployment "web" created without Kogg, running "nginx:1.26"
    And the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    And the Application "shop" is stalled, with the reason "ResourceConflict"
    When the application developer deletes the Application "shop"
    Then the Deployments are:
      | name | image      | owner |
      | web  | nginx:1.26 |       |
