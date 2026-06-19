Feature: Roles
  As a logged-in IAM admin
  I want to manage system roles
  So that I can control user permissions

  Background:
    Given I am logged in

  Scenario: Roles page loads with create button
    When I navigate to the roles page
    Then I should see the roles page
    And I should see the create role button
    And I should see the roles data
