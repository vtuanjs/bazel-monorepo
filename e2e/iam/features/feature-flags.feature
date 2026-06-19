Feature: Feature Flags
  As a logged-in IAM admin
  I want to view feature flags
  So that I can track which features are enabled

  Background:
    Given I am logged in

  Scenario: Feature flags page loads
    When I navigate to the feature flags page
    Then I should see the feature flags page
    And I should see the feature flags data
