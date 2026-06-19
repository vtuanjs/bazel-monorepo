Feature: Organizations
  As a logged-in IAM admin
  I want to manage organizations
  So that I can group users by tenant

  Background:
    Given I am logged in

  Scenario: Organizations page loads with create button
    When I navigate to the organizations page
    Then I should see the organizations page
    And I should see the create organization button
    And I should see the organizations data
